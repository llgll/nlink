package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/nlink/nlink-server/api/swagger"
	"github.com/nlink/nlink-server/config"
	"github.com/nlink/nlink-server/internal/cache"
	"github.com/nlink/nlink-server/internal/controller"
	"github.com/nlink/nlink-server/internal/network/quic"
	"github.com/nlink/nlink-server/internal/repository"
	"github.com/nlink/nlink-server/internal/service/device"
	"github.com/nlink/nlink-server/internal/service/ip"
	"github.com/nlink/nlink-server/internal/service/monitor"
	"github.com/nlink/nlink-server/internal/service/nat"
	"github.com/nlink/nlink-server/internal/service/p2p"
	"github.com/nlink/nlink-server/internal/service/portforward"
	"github.com/nlink/nlink-server/internal/service/relay"
	"github.com/nlink/nlink-server/internal/service/user"
	"github.com/nlink/nlink-server/internal/workerpool"
	"github.com/nlink/nlink-server/pkg/logger"
	"github.com/nlink/nlink-server/router"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// NLink Server API
//
// @title           NLink Server API
// @version         1.0.0
// @description     NLink 去中心化 P2P 虚拟内网 - HTTP API 接口文档
// @host            localhost:8082
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// 1. Parse config flag.
	// 1. 解析配置文件路径命令行参数。
	configPath := flag.String("config", "./configs/config.yaml", "path to config file")
	flag.Parse()

	// 2. Load config using viper.
	// 2. 使用 viper 加载配置文件。
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 3. Initialize logger (zap).
	// 3. 初始化日志记录器（zap）。
	logger, err := initLogger(cfg.Log)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// Log server startup info.
	// 记录服务器启动信息。
	logger.Info("starting NLink server",
		zap.String("version", cfg.Server.Version),
		zap.String("name", cfg.Server.Name),
	)

	// 4. Connect to MySQL.
	// 4. 连接 MySQL 数据库。
	mysqlCfg := repository.Config{
		Host:         cfg.Database.Host,
		Port:         cfg.Database.Port,
		User:         cfg.Database.Username,
		Password:     cfg.Database.Password,
		DBName:       cfg.Database.Database,
		MaxOpenConns: cfg.Database.MaxOpenConns,
		MaxIdleConns: cfg.Database.MaxIdleConns,
		MaxLifetime:  int(cfg.Database.ConnMaxLifetime.Seconds()),
	}
	db, err := repository.New(mysqlCfg, logger)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()
	logger.Info("database connected")

	// 5. Initialize caches.
	// 5. 初始化缓存。
	appCache := cache.New(cfg.Cache.HeartbeatTimeout)
	logger.Info("cache initialized")

	// 6. Create worker pool.
	// 6. 创建工作池。
	pool := workerpool.NewPool(cfg.WorkerPool.WorkerCount, cfg.WorkerPool.QueueCapacity, cfg.WorkerPool.TaskTimeout)
	defer pool.Stop()
	if err := pool.Start(); err != nil {
		logger.Fatal("failed to start worker pool", zap.Error(err))
	}
	logger.Info("worker pool started",
		zap.Int("workers", cfg.WorkerPool.WorkerCount),
		zap.Int("queueCapacity", cfg.WorkerPool.QueueCapacity),
	)

	// 7. Initialize repositories.
	// 7. 初始化数据仓库层。
	userRepo := repository.NewUserRepository(db) // userRepo handles user data persistence.
	// userRepo 处理用户数据持久化。
	tokenRepo := repository.NewTokenRepository(db) // tokenRepo handles auth token persistence.
	// tokenRepo 处理认证令牌持久化。
	deviceRepo := repository.NewDeviceRepository(db) // deviceRepo handles device data persistence.
	// deviceRepo 处理设备数据持久化。
	portForwardRepo := repository.NewPortForwardRepository(db) // portForwardRepo handles port forward rule persistence.
	// portForwardRepo 处理端口转发规则持久化。

	// 8. Initialize business managers.
	// 8. 初始化业务管理层。

	// User manager and auth service.
	// 用户管理器和认证服务。
	userMgr := user.NewManager(userRepo, appCache, cfg.User, logger) // userMgr manages user CRUD operations.
	// userMgr 管理用户的增删改查操作。
	authSvc := user.NewAuthService(userRepo, tokenRepo, appCache, cfg.User, logger) // authSvc handles authentication.
	// authSvc 处理用户认证。
	pwdSvc := user.NewPasswordService(userRepo, logger) // pwdSvc handles password hashing and verification.
	// pwdSvc 处理密码哈希和验证。
	_ = pwdSvc // Used by HTTP handlers.

	// Device manager.
	// 设备管理器。
	deviceMgr := device.NewManager(deviceRepo, appCache, *cfg, logger)

	// Start stale device checker (backup for missed disconnect events).
	// 启动心跳超时检查器（作为连接断开事件丢失时的兜底机制）。
	deviceMgr.StartStaleChecker(cfg.Cache.HeartbeatTimeout)
	logger.Info("stale device checker started", zap.Duration("interval", cfg.Cache.HeartbeatTimeout))

	// IP allocator (using 10.0.0.0/24 subnet for virtual network).
	// IP 分配器（使用 10.0.0.0/24 子网作为虚拟网络）。
	ipAlloc, err := ip.NewAllocator("10.0.0.0/24", logger)
	if err != nil {
		logger.Fatal("failed to create IP allocator", zap.Error(err))
	}
	// Start IP recycler to reclaim unused virtual IPs.
	// 启动 IP 回收器以回收未使用的虚拟 IP。
	ipRecycler := ip.NewRecycler(appCache, ipAlloc, cfg.Cache.IPRecycleInterval, logger)
	ipRecycler.Start()
	defer ipRecycler.Stop()

	// NAT detector and strategy selector.
	// NAT 探测器和策略选择器。
	natDetector := nat.NewDetector([]string{}, logger) // TODO: Add STUN servers.
	// natDetector 检测设备的 NAT 类型。
	strategySelector := nat.NewStrategySelector(logger)
	// strategySelector 根据 NAT 类型选择最优打洞策略。
	_ = natDetector
	_ = strategySelector

	// P2P signaler.
	// P2P 信令服务。
	signaler := p2p.NewSignaler(appCache, logger)
	// signaler 负责 P2P 打洞信令的交换。
	sessionMgr := p2p.NewSessionManager(logger)
	// sessionMgr 管理 P2P 会话生命周期。
	_ = sessionMgr

	// Port forward manager.
	// 端口转发管理器。
	pfManager := portforward.NewManager(db.DB, portForwardRepo, appCache, cfg.PortForward, pool, logger)
	// pfManager 管理端口转发规则的增删改查和执行。

	// Relay service.
	// 中继服务。
	relaySvc := relay.NewService(cfg.Relay, logger)
	// relaySvc 在 P2P 打洞失败时提供数据中继转发。
	defer relaySvc.CloseAll()

	// Monitor.
	// 监控模块。
	statsCollector := monitor.NewCollector(appCache, logger)
	// statsCollector 定期采集系统运行指标。
	statsCollector.Start(30 * time.Second)
	defer statsCollector.Stop()

	alarmMgr := monitor.NewAlarmManager(logger)
	// alarmMgr 监控指标并在超过阈值时触发告警。
	alarmMgr.SetThresholds(
		cfg.Network.MaxConnections,
		cfg.Network.MaxConnections,
		100,          // max relay sessions
		10*1024*1024, // 10 MB/s
	)

	logExporter := monitor.NewLogExporter("./logs", logger)
	// logExporter 负责将日志导出到文件系统。
	_ = logExporter

	logger.Info("business managers initialized")

	// Create QUIC message handler.
	// 创建 QUIC 消息处理器。
	handler := quic.NewHandler(
		appCache,
		authSvc,
		deviceMgr,
		signaler,
		pfManager,
		*cfg,
		logger,
	)

	// 9. Start QUIC server.
	// 9. 启动 QUIC 服务器。
	// 9. Load TLS config for QUIC server.
	// 9. 加载 QUIC 服务器 TLS 配置。
	tlsCfg, err := loadTLSConfig(cfg.Network.TLS.CertFile, cfg.Network.TLS.KeyFile, logger)
	if err != nil {
		logger.Fatal("failed to load TLS config", zap.Error(err))
	}

	quicServer := quic.NewServer(
		cfg.Network,
		tlsCfg,
		appCache,
		authSvc,
		handler,
		pool,
		logger,
	)

	// Wire up the broadcaster so the handler can look up connections for relay.
	handler.SetBroadcaster(quicServer)

	if err := quicServer.Start(); err != nil {
		logger.Fatal("failed to start QUIC server", zap.Error(err))
	}
	defer quicServer.Stop()

	// Log QUIC server started.
	// 记录 QUIC 服务器启动成功。
	logger.Info("QUIC server started",
		zap.Int("port", cfg.Network.QUICPort),
	)

	// Start HTTP API server for port forward rule management.
	// 启动 HTTP API 服务器用于端口转发规则管理。
	pfHandler := controller.NewPortForwardHandler(pfManager, logger)
	userHandler := controller.NewUserHandler(authSvc, userMgr, logger)
	deviceHandler := controller.NewDeviceHandler(deviceMgr, logger)
	meshHandler := controller.NewMeshHandler(deviceMgr, quicServer, logger)
	mux := router.NewRouter(userHandler, deviceHandler, pfHandler, meshHandler, authSvc, logger)

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.HTTPPort),
		Handler: mux,
	}

	// Start HTTP server in a separate goroutine.
	// 在单独的协程中启动 HTTP 服务器。
	go func() {
		logger.Info("HTTP API server starting", zap.String("addr", fmt.Sprintf(":%d", cfg.Server.HTTPPort)))
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", zap.Error(err))
		}
	}()

	// 获取本机 IP 地址并输出启动信息
	localIP := getLocalIP()
	logger.Info("========================================")
	logger.Info("NLink 服务器启动成功！")
	logger.Info("========================================")
	logger.Info("QUIC 服务地址 (UDP)",
		zap.String("local", fmt.Sprintf("%s:%d", localIP, cfg.Network.QUICPort)),
		zap.String("all", fmt.Sprintf("0.0.0.0:%d", cfg.Network.QUICPort)),
	)
	logger.Info("HTTP API 服务地址 (TCP)",
		zap.String("local", fmt.Sprintf("%s:%d", localIP, cfg.Server.HTTPPort)),
		zap.String("all", fmt.Sprintf("0.0.0.0:%d", cfg.Server.HTTPPort)),
	)
	logger.Info("数据库连接",
		zap.String("host", cfg.Database.Host),
		zap.Int("port", cfg.Database.Port),
		zap.String("database", cfg.Database.Database),
	)
	logger.Info("========================================")
	logger.Info("客户端连接配置：")
	logger.Info(fmt.Sprintf("  服务器地址: %s:%d", localIP, cfg.Network.QUICPort))
	logger.Info(fmt.Sprintf("  或使用域名: your-domain.com:%d", cfg.Network.QUICPort))
	logger.Info("========================================")

	// 10. Wait for signal (SIGINT/SIGTERM) for graceful shutdown.
	// 10. 等待信号（SIGINT/SIGTERM）以优雅关闭。
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	sig := <-sigCh
	logger.Info("received shutdown signal", zap.String("signal", sig.String()))

	// Graceful shutdown with timeout.
	// 带超时的优雅关闭。
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Shutdown HTTP server gracefully.
	// 优雅关闭 HTTP 服务器。
	logger.Info("shutting down HTTP server...")
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("HTTP server shutdown error", zap.Error(err))
	}

	logger.Info("NLink server stopped gracefully")
}

// getLocalIP 获取本机局域网 IP 地址
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "127.0.0.1"
}

// loadTLSConfig loads TLS configuration from certificate and key files.
// If the files don't exist, it generates a self-signed certificate.
// loadTLSConfig 从证书和密钥文件加载 TLS 配置。
// 如果文件不存在，则生成自签名证书。
func loadTLSConfig(certFile, keyFile string, logger *zap.Logger) (*tls.Config, error) {
	// Try to load existing certificate files.
	// 尝试加载现有的证书文件。
	if _, err := os.Stat(certFile); err == nil {
		if _, err := os.Stat(keyFile); err == nil {
			cert, err := tls.LoadX509KeyPair(certFile, keyFile)
			if err != nil {
				return nil, fmt.Errorf("load TLS certificate: %w", err)
			}
			logger.Info("TLS certificate loaded from files",
				zap.String("certFile", certFile),
				zap.String("keyFile", keyFile),
			)
			return &tls.Config{
				Certificates: []tls.Certificate{cert},
				NextProtos:   []string{"nlink"},
			}, nil
		}
	}

	// Certificate files don't exist, generate self-signed certificate.
	// 证书文件不存在，生成自签名证书。
	logger.Warn("TLS certificate files not found, generating self-signed certificate",
		zap.String("certFile", certFile),
		zap.String("keyFile", keyFile),
	)

	cert, err := generateSelfSignedCert(certFile, keyFile)
	if err != nil {
		return nil, fmt.Errorf("generate self-signed certificate: %w", err)
	}

	logger.Info("self-signed TLS certificate generated")
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"nlink"},
	}, nil
}

// generateSelfSignedCert generates a self-signed certificate and saves it to disk.
// generateSelfSignedCert 生成自签名证书并保存到磁盘。
func generateSelfSignedCert(certFile, keyFile string) (tls.Certificate, error) {
	// Generate ECDSA private key.
	// 生成 ECDSA 私钥。
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("generate private key: %w", err)
	}

	// Create certificate template.
	// 创建证书模板。
	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("generate serial number: %w", err)
	}

	template := x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			Organization: []string{"NLink"},
			CommonName:   "NLink Server",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour), // 1 year validity.
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP("0.0.0.0"), net.ParseIP("127.0.0.1")},
		DNSNames:              []string{"localhost", "*.nlink.local"},
	}

	// Create the certificate.
	// 创建证书。
	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("create certificate: %w", err)
	}

	// Ensure the directories exist.
	// 确保目录存在。
	if err := os.MkdirAll(filepath.Dir(certFile), 0755); err != nil {
		return tls.Certificate{}, fmt.Errorf("create cert directory: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(keyFile), 0755); err != nil {
		return tls.Certificate{}, fmt.Errorf("create key directory: %w", err)
	}

	// Save certificate to file.
	// 保存证书到文件。
	certOut, err := os.Create(certFile)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("create cert file: %w", err)
	}
	defer certOut.Close()

	if err := pem.Encode(certOut, &pem.Block{Type: "CERTIFICATE", Bytes: certDER}); err != nil {
		return tls.Certificate{}, fmt.Errorf("encode cert: %w", err)
	}

	// Save private key to file.
	// 保存私钥到文件。
	keyOut, err := os.Create(keyFile)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("create key file: %w", err)
	}
	defer keyOut.Close()

	privKeyDER, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("marshal private key: %w", err)
	}

	if err := pem.Encode(keyOut, &pem.Block{Type: "EC PRIVATE KEY", Bytes: privKeyDER}); err != nil {
		return tls.Certificate{}, fmt.Errorf("encode key: %w", err)
	}

	// Load the generated certificate.
	// 加载生成的证书。
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("load generated certificate: %w", err)
	}

	return cert, nil
}

// customLogCore 自定义日志核心，输出格式：时间 [级别] [文件路径] 消息
//
// Example:
//
//	2026-05-12 15:54:19 [INFO] [cmd/server/main.go:67] NLink 内核启动中...

type customLogCore struct {
	level  zapcore.LevelEnabler
	out    zapcore.WriteSyncer
	fields []zapcore.Field // 由 With() 积累的字段
}

func newCustomLogCore(enab zapcore.LevelEnabler, out zapcore.WriteSyncer) *customLogCore {
	return &customLogCore{level: enab, out: out}
}

func (c *customLogCore) Enabled(lvl zapcore.Level) bool {
	return c.level.Enabled(lvl)
}

func (c *customLogCore) With(fields []zapcore.Field) zapcore.Core {
	newFields := make([]zapcore.Field, len(c.fields)+len(fields))
	copy(newFields, c.fields)
	copy(newFields[len(c.fields):], fields)
	return &customLogCore{
		level:  c.level,
		out:    c.out,
		fields: newFields,
	}
}

func (c *customLogCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *customLogCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	// 合并 With() 积累的字段与本次调用的字段
	allFields := make([]zapcore.Field, 0, len(c.fields)+len(fields))
	allFields = append(allFields, c.fields...)
	allFields = append(allFields, fields...)

	// 格式：时间 [级别] [文件路径] 消息
	buf := make([]byte, 0, 256)
	buf = append(buf, ent.Time.Format("2006-01-02 15:04:05")...)
	buf = append(buf, " ["...)
	buf = append(buf, ent.Level.CapitalString()...)
	buf = append(buf, "]"...)

	if ent.Caller.Defined {
		buf = append(buf, " ["...)
		buf = append(buf, ent.Caller.TrimmedPath()...)
		buf = append(buf, "]"...)
	}

	buf = append(buf, ' ')
	buf = append(buf, ent.Message...)

	// 追加结构化字段
	if len(allFields) > 0 {
		enc := zapcore.NewMapObjectEncoder()
		for _, f := range allFields {
			f.AddTo(enc)
		}
		for k, v := range enc.Fields {
			buf = append(buf, fmt.Sprintf(" %s=%v", k, v)...)
		}
	}

	buf = append(buf, '\n')

	if ent.Stack != "" {
		buf = append(buf, ent.Stack...)
		buf = append(buf, '\n')
	}

	_, err := c.out.Write(buf)
	return err
}

func (c *customLogCore) Sync() error {
	return c.out.Sync()
}

// initLogger 初始化日志记录器。
// 日志同时输出到控制台和文件，文件采用每日一个文件的模式，
// 文件名格式为 server-YYYY-MM-DD.log。
// 使用 pkg/logger 包的轮转写入器，支持每日轮转、按大小轮转、自动清理过期日志。
func initLogger(cfg config.LogConfig) (*zap.Logger, error) {
	// Parse log level.
	// 解析日志级别。
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		level = zapcore.InfoLevel
	}

	// Configure log output.
	// 配置日志输出。
	consoleSyncer := zapcore.AddSync(os.Stdout)
	var writeSyncer zapcore.WriteSyncer
	if cfg.Output != "" {
		// 确保日志目录存在。
		if err := os.MkdirAll(filepath.Dir(cfg.Output), 0755); err != nil {
			return nil, fmt.Errorf("create log directory: %w", err)
		}

		// 使用每日文件轮转写入器。
		rotateCfg := &logger.RotateConfig{
			Filename:   cfg.Output,
			MaxSize:    cfg.MaxSize,
			MaxBackups: cfg.MaxBackups,
			MaxAge:     cfg.MaxAge,
			Compress:   cfg.Compress,
			Daily:      true,
		}
		fileSyncer, err := logger.NewRotatingWriter(rotateCfg)
		if err != nil {
			return nil, fmt.Errorf("create rotating writer: %w", err)
		}
		// 同时写入文件和控制台。
		writeSyncer = zapcore.NewMultiWriteSyncer(fileSyncer, consoleSyncer)
	} else {
		writeSyncer = consoleSyncer
	}

	core := newCustomLogCore(level, writeSyncer)

	zapLogger := zap.New(core,
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)

	logger.SetGlobal(zapLogger)

	return zapLogger, nil
}
