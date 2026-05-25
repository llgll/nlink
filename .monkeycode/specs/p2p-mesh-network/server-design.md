# P2P去中心化虚拟网络系统 - 服务端结构设计

Feature Name: p2p-server-design
Updated: 2026-05-25

## 1. 项目目录结构

```
p2pvpn/
├── cmd/
│   └── server/
│       └── main.go              # 服务端入口
├── internal/
│   ├── core/                    # 核心层 - 基础设施
│   │   ├── tun/
│   │   │   ├── tun.go          # TUN接口定义
│   │   │   ├── tun_linux.go    # Linux实现
│   │   │   ├── tun_darwin.go   # macOS实现
│   │   │   ├── tun_windows.go  # Windows实现
│   │   │   └── tun_test.go
│   │   │
│   │   ├── ice/
│   │   │   ├── agent.go        # ICE代理
│   │   │   ├── candidate.go    # 候选地址管理
│   │   │   ├── stun/
│   │   │   │   └── client.go   # STUN客户端
│   │   │   ├── turn/
│   │   │   │   └── client.go   # TURN客户端
│   │   │   └── agent_test.go
│   │   │
│   │   ├── quic/
│   │   │   ├── conn.go         # QUIC连接
│   │   │   ├── mux.go          # 多路复用器
│   │   │   ├── stream.go       # 数据流
│   │   │   └── conn_test.go
│   │   │
│   │   ├── wg/
│   │   │   ├── device.go       # WireGuard设备
│   │   │   ├── peer.go         # Peer管理
│   │   │   ├── handshake.go    # 握手协议
│   │   │   └── device_test.go
│   │   │
│   │   ├── signal/
│   │   │   ├── client.go       # 信令客户端
│   │   │   ├── message.go      # 消息格式
│   │   │   ├── websocket.go    # WebSocket实现
│   │   │   └── client_test.go
│   │   │
│   │   └── routing/
│   │       ├── table.go        # 路由表
│   │       ├── resolver.go     # 虚拟IP解析
│   │       └── table_test.go
│   │
│   ├── service/                 # 服务层 - 业务逻辑
│   │   ├── forward/
│   │   │   ├── service.go      # 端口转发服务
│   │   │   ├── rule.go         # 转发规则
│   │   │   ├── proxy.go        # TCP/UDP代理
│   │   │   └── service_test.go
│   │   │
│   │   ├── discovery/
│   │   │   ├── service.go      # 节点发现服务
│   │   │   ├── cache.go        # 节点缓存
│   │   │   └── service_test.go
│   │   │
│   │   ├── config/
│   │   │   ├── manager.go      # 配置管理器
│   │   │   ├── validator.go    # 配置验证
│   │   │   ├── watch.go        # 配置热重载
│   │   │   └── manager_test.go
│   │   │
│   │   ├── dns/
│   │   │   ├── server.go       # DNS服务器
│   │   │   ├── resolver.go     # 域名解析
│   │   │   └── server_test.go
│   │   │
│   │   ├── acl/
│   │   │   ├── controller.go   # 访问控制器
│   │   │   ├── rule.go         # 规则定义
│   │   │   └── controller_test.go
│   │   │
│   │   └── connpool/
│   │       ├── pool.go         # 连接池
│   │       ├── stats.go        # 统计信息
│   │       └── pool_test.go
│   │
│   ├── server/                  # 服务端实现
│   │   ├── server.go           # 服务端主结构
│   │   ├── lifecycle.go        # 生命周期管理
│   │   ├── deps.go             # 依赖注入
│   │   ├── options.go          # 配置选项
│   │   └── server_test.go
│   │
│   ├── api/                     # API层
│   │   ├── http/
│   │   │   ├── router.go       # HTTP路由
│   │   │   ├── handler/
│   │   │   │   ├── status.go   # 状态接口
│   │   │   │   ├── peers.go    # 节点接口
│   │   │   │   ├── forwards.go # 转发接口
│   │   │   │   └── config.go   # 配置接口
│   │   │   ├── middleware/
│   │   │   │   ├── auth.go     # 认证中间件
│   │   │   │   ├── logging.go   # 日志中间件
│   │   │   │   └── recovery.go # 错误恢复
│   │   │   └── server.go       # HTTP服务器
│   │   │
│   │   └── rpc/
│   │       ├── service.go      # gRPC服务
│   │       ├── proto/
│   │       │   └── p2pvpn.proto
│   │       └── service_test.go
│   │
│   └── raft/                    # Raft共识层
│       ├── fsm.go              # 有限状态机
│       ├── transport.go        # 传输层
│       ├── snapshot.go         # 快照管理
│       └── raft_test.go
│
├── pkg/                         # 公共包
│   ├── types/
│   │   ├── node.go             # 节点类型定义
│   │   ├── peer.go             # 对端类型定义
│   │   ├── config.go           # 配置类型定义
│   │   └── errors.go           # 错误定义
│   │
│   ├── crypto/
│   │   ├── key.go              # 密钥工具
│   │   └── cert.go             # 证书工具
│   │
│   ├── logger/
│   │   ├── logger.go           # 日志接口
│   │   └── zap.go              # Zap实现
│   │
│   └── utils/
│       ├── net.go              # 网络工具
│       ├── file.go             # 文件工具
│       └── context.go          # Context工具
│
├── configs/
│   ├── config.yaml             # 配置文件示例
│   └── config.test.yaml        # 测试配置
│
├── scripts/
│   ├── build.sh                # 构建脚本
│   ├── test.sh                 # 测试脚本
│   └── docker/
│       └── Dockerfile
│
├── docs/
│   ├── architecture.md         # 架构文档
│   └── api.md                  # API文档
│
├── go.mod
├── go.sum
└── Makefile
```

## 2. 包组织原则

### 2.1 分层原则

```
┌─────────────────────────────────────────┐
│  cmd/                                   │
│  入口层，只包含main函数，负责初始化和启动    │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│  internal/server/                       │
│  服务端组装层，负责模块初始化和依赖注入       │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│  internal/api/                          │
│  API适配层，HTTP/gRPC接口实现             │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│  internal/service/                      │
│  业务服务层，业务逻辑实现                   │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│  internal/core/                         │
│  核心层，基础设施实现                       │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│  pkg/                                   │
│  公共层，可被外部引用的通用工具              │
└─────────────────────────────────────────┘
```

### 2.2 依赖方向

```go
// 依赖规则：上层可以依赖下层，同层可以互相依赖，下层不能依赖上层

// 允许：
// service -> core (业务依赖基础设施)
// api -> service (API依赖业务)
// server -> api (服务组装依赖API)

// 禁止：
// core -> service (基础设施依赖业务)
// service -> api (业务依赖API)

// 例外：通过接口解耦
```

### 2.3 接口隔离原则

```go
// internal/core/tun/tun.go
package tun

// Interface 定义在core层，但可以被所有上层使用
type Interface interface {
    Read(buf []byte) (int, error)
    Write(buf []byte) (int, error)
    Close() error
}

// internal/service/forward/service.go
package forward

import "p2pvpn/internal/core/tun"

// Service 依赖TUN接口，而非具体实现
type Service struct {
    tun    tun.Interface
    rules  []Rule
}
```

## 3. 服务端核心结构

### 3.1 Server主结构

```go
// internal/server/server.go
package server

type Server struct {
    // 配置
    config *Config
    
    // 核心层组件
    tunDevice   tun.Interface
    wgDevice    wg.Device
    iceAgent    ice.Agent
    quicMux     quic.Multiplexer
    signalClient signal.Client
    router      routing.Table
    
    // 服务层组件
    forwardService    forward.Service
    discoveryService  discovery.Service
    configManager     config.Manager
    dnsServer         dns.Server
    aclController     acl.Controller
    connPool          connpool.Pool
    
    // Raft组件
    raftNode    *raft.Raft
    raftFSM     *raft.FSM
    
    // API层
    httpServer  *http.Server
    grpcServer  *grpc.Server
    
    // 生命周期管理
    ctx         context.Context
    cancel      context.CancelFunc
    wg          sync.WaitGroup
    
    // 状态
    started     bool
    mu          sync.RWMutex
}

// New 创建服务端实例
func New(opts ...Option) (*Server, error) {
    s := &Server{
        config: DefaultConfig(),
    }
    
    for _, opt := range opts {
        opt(s)
    }
    
    s.ctx, s.cancel = context.WithCancel(context.Background())
    
    return s, nil
}

// Start 启动服务端
func (s *Server) Start() error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if s.started {
        return errors.New("server already started")
    }
    
    // 按依赖顺序启动组件
    if err := s.initCoreLayer(); err != nil {
        return fmt.Errorf("init core layer failed: %w", err)
    }
    
    if err := s.initServiceLayer(); err != nil {
        return fmt.Errorf("init service layer failed: %w", err)
    }
    
    if err := s.initRaftLayer(); err != nil {
        return fmt.Errorf("init raft layer failed: %w", err)
    }
    
    if err := s.initAPILayer(); err != nil {
        return fmt.Errorf("init api layer failed: %w", err)
    }
    
    s.started = true
    
    return nil
}

// Stop 优雅关闭服务端
func (s *Server) Stop() error {
    s.mu.Lock()
    defer s.mu.Unlock()
    
    if !s.started {
        return nil
    }
    
    // 触发取消信号
    s.cancel()
    
    // 等待所有goroutine完成
    s.wg.Wait()
    
    // 按相反顺序关闭组件
    s.stopAPILayer()
    s.stopRaftLayer()
    s.stopServiceLayer()
    s.stopCoreLayer()
    
    s.started = false
    
    return nil
}
```

### 3.2 配置选项模式

```go
// internal/server/options.go
package server

// Option 服务端配置选项
type Option func(*Server)

// WithConfig 设置配置文件路径
func WithConfig(path string) Option {
    return func(s *Server) {
        cfg, err := config.Load(path)
        if err != nil {
            panic(err)
        }
        s.config = cfg
    }
}

// WithTUNDevice 注入自定义TUN设备
func WithTUNDevice(device tun.Interface) Option {
    return func(s *Server) {
        s.tunDevice = device
    }
}

// WithLogger 设置日志记录器
func WithLogger(logger *zap.Logger) Option {
    return func(s *Server) {
        // 设置全局日志
    }
}

// WithRaftEnabled 启用Raft共识
func WithRaftEnabled(enabled bool) Option {
    return func(s *Server) {
        s.config.Raft.Enabled = enabled
    }
}

// 使用示例
func main() {
    server, err := server.New(
        server.WithConfig("/etc/p2pvpn/config.yaml"),
        server.WithLogger(logger),
        server.WithRaftEnabled(true),
    )
    if err != nil {
        log.Fatal(err)
    }
    
    if err := server.Start(); err != nil {
        log.Fatal(err)
    }
}
```

## 4. 依赖注入设计

### 4.1 组件工厂

```go
// internal/server/deps.go
package server

// Dependencies 组件依赖容器
type Dependencies struct {
    // 核心层
    TUN         tun.Interface
    WireGuard   wg.Device
    ICE         ice.Agent
    QUIC        quic.Multiplexer
    Signal      signal.Client
    Router      routing.Table
    
    // 服务层
    Forward     forward.Service
    Discovery   discovery.Service
    Config      config.Manager
    DNS         dns.Server
    ACL         acl.Controller
    ConnPool    connpool.Pool
    
    // Raft
    Raft        *raft.Raft
    RaftFSM     *raft.FSM
    
    // API
    HTTP        *http.Server
    GRPC        *grpc.Server
}

// BuildDependencies 构建组件依赖关系
func BuildDependencies(cfg *Config) (*Dependencies, error) {
    deps := &Dependencies{}
    
    // 1. 构建核心层（基础组件，无依赖）
    if err := deps.buildCoreLayer(cfg); err != nil {
        return nil, err
    }
    
    // 2. 构建服务层（依赖核心层）
    if err := deps.buildServiceLayer(cfg); err != nil {
        return nil, err
    }
    
    // 3. 构建Raft层（依赖服务层进行配置同步）
    if cfg.Raft.Enabled {
        if err := deps.buildRaftLayer(cfg); err != nil {
            return nil, err
        }
    }
    
    // 4. 构建API层（依赖服务层）
    if err := deps.buildAPILayer(cfg); err != nil {
        return nil, err
    }
    
    return deps, nil
}

func (d *Dependencies) buildCoreLayer(cfg *Config) error {
    // TUN设备
    d.TUN = tun.New(tun.Config{
        Name: cfg.TUN.Name,
        MTU:  cfg.TUN.MTU,
    })
    
    // WireGuard设备
    d.WireGuard = wg.NewDevice(wg.Config{
        PrivateKey: cfg.Node.PrivateKey,
        ListenPort: cfg.WireGuard.Port,
    })
    
    // ICE代理
    d.ICE = ice.NewAgent(ice.Config{
        STUNServers: cfg.ICE.STUNServers,
        TURNServers: cfg.ICE.TURNServers,
    })
    
    // QUIC多路复用
    d.QUIC = quic.NewMultiplexer(quic.Config{
        MaxStreams: cfg.QUIC.MaxStreams,
    })
    
    // 信令客户端
    d.Signal = signal.NewClient(signal.Config{
        ServerAddr: cfg.Signal.Server,
        Token:      cfg.Signal.Token,
    })
    
    // 路由表
    d.Router = routing.NewTable(routing.Config{
        VirtualIP: cfg.Node.VirtualIP,
    })
    
    return nil
}

func (d *Dependencies) buildServiceLayer(cfg *Config) error {
    // 连接池（依赖核心层连接）
    d.ConnPool = connpool.New(connpool.Config{
        MaxConns:   cfg.ConnectionPool.MaxConns,
        IdleTimeout: cfg.ConnectionPool.IdleTimeout,
    }, d.WireGuard)
    
    // 配置管理器
    d.Config = config.NewManager(config.Config{
        Path: cfg.Config.Path,
    })
    
    // 节点发现服务（依赖信令客户端）
    d.Discovery = discovery.NewService(discovery.Config{
        BootstrapNodes: cfg.Discovery.BootstrapNodes,
    }, d.Signal)
    
    // 端口转发服务（依赖连接池和TUN）
    d.Forward = forward.NewService(forward.Config{
        Rules: cfg.Forward.Rules,
    }, d.ConnPool, d.TUN)
    
    // DNS服务（依赖路由表）
    d.DNS = dns.NewServer(dns.Config{
        ListenAddr: cfg.DNS.ListenAddr,
    }, d.Router)
    
    // ACL控制器（依赖配置管理器）
    d.ACL = acl.NewController(acl.Config{
        Rules: cfg.ACL.Rules,
    }, d.Config)
    
    return nil
}
```

## 5. 模块初始化顺序

```
初始化阶段 (Start)                       关闭阶段 (Stop)
─────────────────                       ─────────────────

1. Logger (日志系统)                     8. HTTP Server
                                          
2. Config Manager (配置管理)              7. gRPC Server
                                          
3. Core Layer (核心层)                    6. Raft Cluster
   ├─ TUN Device                          
   ├─ WireGuard Device                    5. Service Layer
   ├─ ICE Agent                              ├─ Forward Service
   ├─ QUIC Mux                               ├─ DNS Server
   ├─ Signal Client                          ├─ Discovery Service
   └─ Routing Table                         └─ ACL Controller
                                          
4. Service Layer (服务层)                 4. Core Layer
   ├─ Connection Pool                       ├─ Signal Client
   ├─ Forward Service                        ├─ QUIC Mux
   ├─ Discovery Service                       ├─ ICE Agent
   ├─ Config Manager                          ├─ WireGuard Device
   ├─ DNS Server                             └─ TUN Device
   └─ ACL Controller                        
                                          3. Config Manager
5. Raft Layer (Raft层)
   ├─ Raft FSM                             2. Logger
   └─ Raft Node
                                          
6. API Layer (API层)
   ├─ HTTP Server                          
   └─ gRPC Server                          1. Context Cancel

7. Signal Handler (信号处理)
```

### 5.1 初始化代码示例

```go
// internal/server/lifecycle.go
package server

// initCoreLayer 初始化核心层
func (s *Server) initCoreLayer() error {
    log.Info("initializing core layer...")
    
    // 1. TUN设备
    tunCfg := tun.Config{
        Name:    s.config.TUN.Name,
        MTU:     s.config.TUN.MTU,
        Address: s.config.Node.VirtualIP,
    }
    s.tunDevice, err = tun.New(tunCfg)
    if err != nil {
        return fmt.Errorf("create TUN device failed: %w", err)
    }
    
    // 2. WireGuard设备
    s.wgDevice = wg.NewDevice(wg.Config{
        PrivateKey: s.config.Node.PrivateKey,
        ListenPort: s.config.WireGuard.ListenPort,
    })
    
    // 3. ICE代理
    s.iceAgent = ice.NewAgent(ice.Config{
        STUNServers: s.config.ICE.STUNServers,
    })
    
    // 4. 信令客户端
    s.signalClient = signal.NewClient(signal.Config{
        ServerAddr: s.config.Signal.Server,
    })
    if err := s.signalClient.Connect(); err != nil {
        return fmt.Errorf("connect to signal server failed: %w", err)
    }
    
    // 5. 路由表
    s.router = routing.NewTable(routing.Config{
        LocalVirtualIP: s.config.Node.VirtualIP,
    })
    
    // 启动TUN数据包处理循环
    s.wg.Add(1)
    go s.tunReadLoop()
    
    log.Info("core layer initialized")
    return nil
}

// initServiceLayer 初始化服务层
func (s *Server) initServiceLayer() error {
    log.Info("initializing service layer...")
    
    // 配置管理器
    s.configManager = config.NewManager(config.Config{
        Path: s.config.ConfigFile,
    })
    s.configManager.Watch(s.onConfigChange)
    
    // 连接池
    s.connPool = connpool.New(connpool.Config{}, s.wgDevice)
    
    // 节点发现服务
    s.discoveryService = discovery.NewService(discovery.Config{},
        s.signalClient,
        s.router,
    )
    if err := s.discoveryService.Start(s.ctx); err != nil {
        return err
    }
    
    // 端口转发服务
    s.forwardService = forward.NewService(forward.Config{
        Rules: s.config.Forward.Rules,
    }, s.connPool)
    if err := s.forwardService.Start(s.ctx); err != nil {
        return err
    }
    
    // DNS服务
    s.dnsServer = dns.NewServer(dns.Config{}, s.router)
    s.wg.Add(1)
    go func() {
        defer s.wg.Done()
        if err := s.dnsServer.Start(s.ctx); err != nil {
            log.Error("dns server error", err)
        }
    }()
    
    log.Info("service layer initialized")
    return nil
}
```

## 6. 优雅关闭机制

```go
// internal/server/lifecycle.go

// stopAPILayer 停止API层
func (s *Server) stopAPILayer() {
    log.Info("stopping API layer...")
    
    // 设置关闭超时
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    // 优雅关闭HTTP服务器
    if s.httpServer != nil {
        if err := s.httpServer.Shutdown(ctx); err != nil {
            log.Error("http server shutdown error", err)
        }
    }
    
    // 关闭gRPC服务器
    if s.grpcServer != nil {
        s.grpcServer.GracefulStop()
    }
}

// stopServiceLayer 停止服务层
func (s *Server) stopServiceLayer() {
    log.Info("stopping service layer...")
    
    // 停止端口转发服务
    if s.forwardService != nil {
        if err := s.forwardService.Stop(); err != nil {
            log.Error("forward service stop error", err)
        }
    }
    
    // 停止DNS服务
    if s.dnsServer != nil {
        if err := s.dnsServer.Stop(); err != nil {
            log.Error("dns server stop error", err)
        }
    }
    
    // 停止节点发现服务
    if s.discoveryService != nil {
        if err := s.discoveryService.Stop(); err != nil {
            log.Error("discovery service stop error", err)
        }
    }
    
    // 关闭连接池
    if s.connPool != nil {
        s.connPool.Close()
    }
}

// stopCoreLayer 停止核心层
func (s *Server) stopCoreLayer() {
    log.Info("stopping core layer...")
    
    // 关闭信令客户端
    if s.signalClient != nil {
        s.signalClient.Close()
    }
    
    // 关闭ICE代理
    if s.iceAgent != nil {
        s.iceAgent.Stop()
    }
    
    // 关闭WireGuard设备
    if s.wgDevice != nil {
        s.wgDevice.Close()
    }
    
    // 关闭TUN设备
    if s.tunDevice != nil {
        s.tunDevice.Close()
    }
}

// 信号处理
func (s *Server) handleSignals() {
    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
    
    for sig := range sigCh {
        switch sig {
        case syscall.SIGINT, syscall.SIGTERM:
            log.Info("received shutdown signal", zap.String("signal", sig.String()))
            if err := s.Stop(); err != nil {
                log.Error("server stop error", err)
            }
            return
            
        case syscall.SIGHUP:
            log.Info("received reload signal")
            if err := s.ReloadConfig(); err != nil {
                log.Error("config reload error", err)
            }
        }
    }
}
```

## 7. 错误处理规范

### 7.1 错误定义

```go
// pkg/types/errors.go
package types

import "errors"

// 标准错误码
type ErrorCode int

const (
    ErrCodeUnknown     ErrorCode = 0
    ErrCodeInvalidConfig         = 1001
    ErrCodeTUNCreateFailed       = 2001
    ErrCodeTUNWriteFailed        = 2002
    ErrCodeTUNReadFailed         = 2003
    ErrCodeICEGatherFailed       = 3001
    ErrCodeICEConnectFailed      = 3002
    ErrCodeWGHandshakeFailed     = 4001
    ErrCodePeerNotFound          = 5001
    ErrCodeForwardRuleInvalid    = 6001
    ErrCodeRaftNotLeader         = 7001
    ErrCodeConfigInvalid         = 8001
)

// ServerError 服务端错误
type ServerError struct {
    Code    ErrorCode
    Message string
    Err     error
    Details map[string]interface{}
}

func (e *ServerError) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
    }
    return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *ServerError) Unwrap() error {
    return e.Err
}

// 预定义错误
var (
    ErrTUNDeviceExists   = errors.New("TUN device already exists")
    ErrPeerNotConnected  = errors.New("peer not connected")
    ErrInvalidIP       = errors.New("invalid IP address")
    ErrConfigNotFound    = errors.New("config file not found")
    ErrRaftTimeout       = errors.New("raft operation timeout")
)
```

### 7.2 错误处理模式

```go
// 模式1: 错误包装
func (s *Service) DoSomething() error {
    if err := s.validate(); err != nil {
        return &types.ServerError{
            Code:    types.ErrCodeConfigInvalid,
            Message: "validation failed",
            Err:     err,
            Details: map[string]interface{}{
                "service": s.name,
            },
        }
    }
    return nil
}

// 模式2: 错误断言
func handleError(err error) {
    if serverErr, ok := err.(*types.ServerError); ok {
        switch serverErr.Code {
        case types.ErrCodeTUNCreateFailed:
            // 特殊处理TUN错误
            restartTUNService()
        case types.ErrCodeRaftNotLeader:
            // 重定向到Leader
            redirectToLeader()
        }
    }
}

// 模式3: 错误恢复
func (s *Server) runWithRecovery(fn func() error) {
    defer func() {
        if r := recover(); r != nil {
            log.Error("panic recovered", 
                zap.Any("panic", r),
                zap.String("stack", debug.Stack()))
        }
    }()
    
    if err := fn(); err != nil {
        log.Error("operation failed", zap.Error(err))
    }
}
```

## 8. 日志规范

```go
// pkg/logger/logger.go
package logger

import (
    "go.uber.org/zap"
    "go.uber.org/zap/zapcore"
)

// Logger 日志接口
type Logger interface {
    Debug(msg string, fields ...zap.Field)
    Info(msg string, fields ...zap.Field)
    Warn(msg string, fields ...zap.Field)
    Error(msg string, fields ...zap.Field)
    Fatal(msg string, fields ...zap.Field)
    
    With(fields ...zap.Field) Logger
}

// 结构化日志字段规范
const (
    // 通用字段
    FieldNodeID     = "node_id"
    FieldPeerID     = "peer_id"
    FieldRemoteAddr = "remote_addr"
    FieldLocalAddr  = "local_addr"
    FieldDuration   = "duration"
    FieldError      = "error"
    
    // 网络相关
    FieldVirtualIP  = "virtual_ip"
    FieldRealIP     = "real_ip"
    FieldPort       = "port"
    FieldProtocol   = "protocol"
    
    // 性能相关
    FieldBytesSent     = "bytes_sent"
    FieldBytesReceived = "bytes_received"
    FieldLatency       = "latency_ms"
    FieldPacketLoss    = "packet_loss"
)

// 使用示例
func (s *Server) handleConnection(conn net.Conn) {
    s.logger.Info("new connection",
        zap.String(FieldPeerID, conn.PeerID()),
        zap.String(FieldRemoteAddr, conn.RemoteAddr().String()),
        zap.String(FieldVirtualIP, conn.VirtualIP().String()),
    )
}
```

## 9. 配置结构

```go
// pkg/types/config.go
package types

// Config 服务端配置
type Config struct {
    Node     NodeConfig     `yaml:"node"`
    TUN      TUNConfig      `yaml:"tun"`
    WireGuard WGConfig      `yaml:"wireguard"`
    ICE      ICEConfig      `yaml:"ice"`
    Signal   SignalConfig   `yaml:"signal"`
    Forward  ForwardConfig  `yaml:"forward"`
    DNS      DNSConfig      `yaml:"dns"`
    HTTP     HTTPConfig     `yaml:"http"`
    Raft     RaftConfig     `yaml:"raft"`
    Log      LogConfig      `yaml:"log"`
}

type NodeConfig struct {
    ID         string `yaml:"id"`
    PrivateKey string `yaml:"private_key"`
    VirtualIP  string `yaml:"virtual_ip"`
}

type TUNConfig struct {
    Name    string `yaml:"name"`
    MTU     int    `yaml:"mtu"`
    Persist bool   `yaml:"persist"`
}

type WGConfig struct {
    ListenPort      int    `yaml:"listen_port"`
    FirewallMark    int    `yaml:"firewall_mark"`
    Table           int    `yaml:"table"`
}

type ICEConfig struct {
    STUNServers []string      `yaml:"stun_servers"`
    TURNServers []TURNServer  `yaml:"turn_servers"`
    GatherTimeout int        `yaml:"gather_timeout"`
}

type RaftConfig struct {
    Enabled     bool     `yaml:"enabled"`
    NodeID      string   `yaml:"node_id"`
    DataDir     string   `yaml:"data_dir"`
    BindAddr    string   `yaml:"bind_addr"`
    Peers       []string `yaml:"peers"`
}
```

## 10. 测试结构

```
internal/
├── core/
│   └── tun/
│       ├── tun_test.go
│       └── testdata/
│           └── mock_device.go
├── service/
│   └── forward/
│       ├── service_test.go
│       └── integration_test.go
└── server/
    ├── server_test.go
    └── fixtures/
        └── config.yaml
```

### 测试原则

1. **单元测试**: 每个模块独立测试，使用mock对象
2. **集成测试**: 在tests/integration目录，测试模块间协作
3. **端到端测试**: 在tests/e2e目录，测试完整链路
4. **基准测试**: 关键路径（如TUN读写、加密）需要benchmark

```go
// internal/core/tun/tun_test.go
func TestTUNDevice(t *testing.T) {
    // 使用testcontainer或mock
    tun, err := New(Config{Name: "test0"})
    require.NoError(t, err)
    defer tun.Close()
    
    // 测试读写
    packet := make([]byte, 100)
    n, err := tun.Read(packet)
    require.NoError(t, err)
    assert.Greater(t, n, 0)
}
```

---

这份服务端结构设计涵盖了项目组织、依赖管理、生命周期、错误处理和测试等方面。需要我展开某个特定部分（如Raft集成或API路由设计）吗？
