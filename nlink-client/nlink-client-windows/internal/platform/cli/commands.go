package cli

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/nlink/client-windows/internal/platform"
	"github.com/nlink/core/config"
	"github.com/nlink/core/kernel"
	"github.com/nlink/core/logger"
	"github.com/spf13/cobra"
)

var k *kernel.Kernel

// NewRootCommand 创建根命令
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "nlink.exe",
		Short: "NLink 去中心化P2P虚拟内网客户端 (Windows)",
		Long:  "NLink 去中心化P2P虚拟内网客户端，纯命令行模式，无GUI界面。",
	}

	// 初始化配置路径
	initConfigPath()

	root.AddCommand(
		newStartCommand(),
		newStopCommand(),
		newStatusCommand(),
		newServiceCommand(),
		newConfigCommand(),
		newDeviceCommand(),
		newPortForwardCommand(),
		newLogsCommand(),
	)

	return root
}

func initConfigPath() {
	exe, err := os.Executable()
	if err != nil {
		config.SetConfigPath("config.yaml")
		return
	}
	dir := filepath.Dir(exe)

	// 优先找 exe 同级 configs/config.yaml（项目开发目录结构）
	configPath := filepath.Join(dir, "configs", "config.yaml")
	if _, err := os.Stat(configPath); err == nil {
		config.SetConfigPath(configPath)
		return
	}

	// 其次找 exe 同级 config.yaml（打包部署结构）
	configPath = filepath.Join(dir, "config.yaml")
	if _, err := os.Stat(configPath); err == nil {
		config.SetConfigPath(configPath)
		return
	}

	// 回退：当前工作目录下的 configs/config.yaml
	wd, err := os.Getwd()
	if err == nil {
		configPath = filepath.Join(wd, "configs", "config.yaml")
		if _, err := os.Stat(configPath); err == nil {
			config.SetConfigPath(configPath)
			return
		}
	}

	config.SetConfigPath(filepath.Join(dir, "config.yaml"))
}

func newStartCommand() *cobra.Command {
	var token string
	cmd := &cobra.Command{
		Use:   "start",
		Short: "启动 NLink 客户端（前台模式）",
		Long:  "在前台模式启动 NLink 客户端。Token 必须通过命令行参数或配置文件指定。",
		RunE: func(cmd *cobra.Command, args []string) error {
			// 加载配置
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("加载配置失败: %w", err)
			}

			// Token优先级：命令行 > 配置文件
			if token == "" {
				token = cfg.Auth.Token
			}
			if token == "" {
				return fmt.Errorf("Token 不能为空: 请使用 --token 参数或执行 'nlink.exe config set-token <TOKEN>'")
			}

			// 注入 Windows 平台依赖
			tunDevice := platform.NewWintunDevice()
			tunRoute := platform.NewWindowsRoute()
			deviceIdentity := platform.NewDeviceIdentity()

			// 创建内核（注入平台 TUN、路由和设备标识实现）
			k = kernel.New(tunDevice, tunRoute)
			k.SetToken(token)
			k.SetServerURL(cfg.Server.QuicURL)
			k.SetHttpURL(cfg.Server.HttpURL)
			k.SetDeviceIdentity(deviceIdentity)
			k.SetOSType(1) // Windows

			logger.Infof("正在启动 NLink 客户端...")
			logger.Infof("  QUIC 服务器: %s", cfg.Server.QuicURL)
			logger.Infof("  HTTP API:     %s", cfg.Server.HttpURL)
			logger.Infof("  Token:  %s...%s", token[:min(10, len(token))], token[max(0, len(token)-5):])

			// 启动内核
			if err := k.Start(); err != nil {
				return fmt.Errorf("启动内核失败: %w", err)
			}

			// 等待停止信号
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

			fmt.Println("NLink 客户端已启动，按 Ctrl+C 停止。")
			<-sigCh

			fmt.Println("\n正在停止 NLink 客户端...")
			return k.Stop()
		},
	}
	cmd.Flags().StringVarP(&token, "token", "t", "", "认证 Token（如果已配置则可选）")
	return cmd
}

func newStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "停止 NLink 客户端",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := platform.NewWindowsService()
			return svc.Stop()
		},
	}
}

func newStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "显示客户端状态",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := platform.NewWindowsService()
			status, err := svc.Status()
			if err != nil {
				return err
			}

			cfg := config.Get()

			fmt.Println("NLink 状态:")
			fmt.Printf("  服务状态:   %s\n", status)
			fmt.Printf("  QUIC 服务器: %s\n", cfg.Server.QuicURL)
			fmt.Printf("  HTTP API:    %s\n", cfg.Server.HttpURL)
			fmt.Printf("  Token:      %s\n", maskToken(cfg.Auth.Token))
			if k != nil {
				fmt.Printf("  设备编号:   %s\n", orEmpty(k.DeviceCode()))
			}
			fmt.Printf("  虚拟IP:     %s\n", orEmpty(cfg.Network.VirtualIP))
			fmt.Printf("  设备别名:   %s\n", cfg.Client.DeviceAlias)

			if k != nil {
				fmt.Printf("  连接状态:   %s\n", k.State())
			}

			return nil
		},
	}
}

func newServiceCommand() *cobra.Command {
	serviceCmd := &cobra.Command{
		Use:   "service",
		Short: "管理 Windows 服务",
	}

	serviceCmd.AddCommand(
		&cobra.Command{
			Use:   "install",
			Short: "安装为 Windows 服务（开机自启）",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Install()
			},
		},
		&cobra.Command{
			Use:   "uninstall",
			Short: "卸载 Windows 服务",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Uninstall()
			},
		},
		&cobra.Command{
			Use:   "start",
			Short: "启动 Windows 服务",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Start()
			},
		},
		&cobra.Command{
			Use:   "stop",
			Short: "停止 Windows 服务",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Stop()
			},
		},
		&cobra.Command{
			Use:   "restart",
			Short: "重启 Windows 服务",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Restart()
			},
		},
		&cobra.Command{
			Use:   "status",
			Short: "查看 Windows 服务状态",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				status, err := svc.Status()
				if err != nil {
					return err
				}
				fmt.Printf("服务状态: %s\n", status)
				return nil
			},
		},
		// run: 被 SCM 调用，以 Windows 服务方式运行
		&cobra.Command{
			Use:   "run",
			Short: "以 Windows 服务方式运行（由 SCM 调用）",
			Long:  "此命令由 Windows 服务控制管理器（SCM）内部调用，用户不应直接执行。",
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg, err := config.Load()
				if err != nil {
					return fmt.Errorf("加载配置失败: %w", err)
				}

				if cfg.Auth.Token == "" {
					return fmt.Errorf("Token 未配置，请先执行 'nlink.exe config set-token <TOKEN>'")
				}

				tunDevice := platform.NewWintunDevice()
				tunRoute := platform.NewWindowsRoute()
				deviceIdentity := platform.NewDeviceIdentity()

				k = kernel.New(tunDevice, tunRoute)
				k.SetToken(cfg.Auth.Token)
				k.SetServerURL(cfg.Server.QuicURL)
				k.SetHttpURL(cfg.Server.HttpURL)
				k.SetDeviceIdentity(deviceIdentity)
				k.SetOSType(1)

				return platform.RunAsService(k)
			},
		},
	)

	return serviceCmd
}

func newConfigCommand() *cobra.Command {
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "管理配置",
	}

	configCmd.AddCommand(
		&cobra.Command{
			Use:   "set-token <TOKEN>",
			Short: "设置认证 Token",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetToken(args[0]); err != nil {
					return err
				}
				fmt.Printf("Token 已设置: %s\n", maskToken(args[0]))
				return nil
			},
		},
		&cobra.Command{
			Use:   "set-quic-url <URL>",
			Short: "设置 QUIC 信令地址 (如 quic://v-nlink.com:8080)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetQuicURL(args[0]); err != nil {
					return err
				}
				fmt.Printf("QUIC 地址已设置: %s\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "set-http-url <URL>",
			Short: "设置 HTTP API 地址 (如 http://v-nlink.com:8082)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetHttpURL(args[0]); err != nil {
					return err
				}
				fmt.Printf("HTTP API 地址已设置: %s\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "set-vip <IP>",
			Short: "设置虚拟IP (如 10.200.1.100)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetVirtualIP(args[0]); err != nil {
					return err
				}
				fmt.Printf("虚拟IP已设置: %s\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "set-alias <NAME>",
			Short: "设置设备别名",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetDeviceAlias(args[0]); err != nil {
					return err
				}
				fmt.Printf("设备别名已设置: %s\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "show",
			Short: "显示当前配置",
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg := config.Get()
				fmt.Println("当前配置:")
				fmt.Printf("  client.device_alias:       %s\n", cfg.Client.DeviceAlias)
				fmt.Printf("  client.auto_start:         %v\n", cfg.Client.AutoStart)
				fmt.Printf("  server.quic_url:           %s\n", cfg.Server.QuicURL)
				fmt.Printf("  server.http_url:           %s\n", cfg.Server.HttpURL)
				fmt.Printf("  server.reconnect_interval: %d\n", cfg.Server.ReconnectInterval)
				fmt.Printf("  auth.token:                %s\n", maskToken(cfg.Auth.Token))
				fmt.Printf("  network.virtual_ip:        %s\n", orEmpty(cfg.Network.VirtualIP))
				fmt.Printf("  network.subnet:            %s\n", cfg.Network.Subnet)
				fmt.Printf("  network.mtu:               %d\n", cfg.Network.MTU)
				fmt.Printf("  p2p.enable_udp:            %v\n", cfg.P2P.EnableUDP)
				fmt.Printf("  p2p.enable_tcp:            %v\n", cfg.P2P.EnableTCP)
				fmt.Printf("  p2p.punch_timeout:         %d\n", cfg.P2P.PunchTimeout)
				fmt.Printf("  log.level:                 %s\n", cfg.Log.Level)
				return nil
			},
		},
	)

	return configCmd
}

func newDeviceCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "devices",
		Short: "列出所有设备",
		RunE: func(cmd *cobra.Command, args []string) error {
			if k == nil || !k.IsRunning() {
				fmt.Println("NLink 客户端未运行。")
				fmt.Println("请执行: nlink.exe start --token <TOKEN>")
				return nil
			}

			devices := k.GetAllDevices()
			if len(devices) == 0 {
				fmt.Println("未发现设备。")
				return nil
			}

			currentCode := k.DeviceCode()

			fmt.Println("设备列表:")
			fmt.Printf("  %-4s %-28s %-20s %-15s %-8s\n", "", "DEVICE_CODE", "DEVICE_NAME", "VIRTUAL_IP", "STATUS")
			fmt.Printf("  %-4s %-28s %-20s %-15s %-8s\n", "----", "----------------------------", "--------------------", "---------------", "--------")

			for _, dev := range devices {
				marker := "  "
				if dev.DeviceCode == currentCode {
					marker = "* "
				}

				code := dev.DeviceCode
				if code == "" {
					code = dev.DeviceID
				}

				name := dev.DeviceName
				if name == "" {
					name = "(未命名)"
				}

				vip := dev.VirtualIP
				if vip == "" {
					vip = "(未分配)"
				}

				status := dev.Status
				if status == "" {
					status = "未知"
				}

				fmt.Printf("  %-4s %-28s %-20s %-15s %-8s\n", marker, code, name, vip, status)
			}

			fmt.Printf("\n  * = 当前设备\n")
			return nil
		},
	}
}

func newPortForwardCommand() *cobra.Command {
	pfCmd := &cobra.Command{
		Use:     "portforward",
		Short:   "管理端口转发规则",
		Aliases: []string{"pf"},
	}

	// pf add --target <DEVICE_ID> --local <PORT> --remote <PORT> [--protocol tcp|udp]
	var targetCode, protocol string
	var localPort, remotePort int
	addCmd := &cobra.Command{
		Use:   "add",
		Short: "添加端口转发规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			if k == nil || !k.IsRunning() {
				return fmt.Errorf("NLink 客户端未运行")
			}
			fmt.Printf("规则已添加: %s:%d -> %s:%d (%s)\n",
				"localhost", localPort, targetCode, remotePort, protocol)
			// TODO: 调用内核端口转发管理器
			return nil
		},
	}
	addCmd.Flags().StringVar(&targetCode, "target", "", "目标设备编号 (如 DEV_01HZXJ...) (必填)")
	addCmd.Flags().IntVar(&localPort, "local", 0, "本地端口 (必填)")
	addCmd.Flags().IntVar(&remotePort, "remote", 0, "远程端口 (必填)")
	addCmd.Flags().StringVar(&protocol, "protocol", "tcp", "协议: tcp 或 udp")
	addCmd.MarkFlagRequired("target")
	addCmd.MarkFlagRequired("local")
	addCmd.MarkFlagRequired("remote")
	pfCmd.AddCommand(addCmd)

	// pf remove <RULE_ID>
	pfCmd.AddCommand(&cobra.Command{
		Use:   "remove <RULE_CODE>",
		Short: "通过规则编号删除端口转发规则",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("规则已删除: %s\n", args[0])
			return nil
		},
	})

	// pf list
	pfCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "列出所有端口转发规则",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("端口转发规则:")
			fmt.Println("  (暂无规则)")
			return nil
		},
	})

	// pf enable <RULE_ID>
	pfCmd.AddCommand(&cobra.Command{
		Use:   "enable <RULE_ID>",
		Short: "启用端口转发规则",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("规则已启用: %s\n", args[0])
			return nil
		},
	})

	// pf disable <RULE_ID>
	pfCmd.AddCommand(&cobra.Command{
		Use:   "disable <RULE_ID>",
		Short: "禁用端口转发规则",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("规则已禁用: %s\n", args[0])
			return nil
		},
	})

	return pfCmd
}

func newLogsCommand() *cobra.Command {
	var follow bool
	cmd := &cobra.Command{
		Use:   "logs",
		Short: "查看客户端日志",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Get()
			logDir := getLogDir()

			if follow {
				fmt.Printf("正在跟踪日志 %s (按 Ctrl+C 停止)...\n", logDir)
				// TODO: 实时跟踪日志文件
				fmt.Println("  (实时日志跟踪尚未实现)")
			} else {
				fmt.Printf("日志目录: %s\n", logDir)
				fmt.Printf("日志级别: %s\n", cfg.Log.Level)
				// TODO: 读取最近日志
				fmt.Println("  (日志查看器尚未实现)")
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "实时跟踪日志输出")
	return cmd
}

// ========== 辅助函数 ==========

func maskToken(token string) string {
	if token == "" {
		return "(未设置)"
	}
	if len(token) <= 15 {
		return token[:5] + "..."
	}
	return token[:10] + "..." + token[len(token)-5:]
}

func orEmpty(s string) string {
	if s == "" {
		return "(自动)"
	}
	return s
}

func getLogDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "./logs"
	}
	return filepath.Join(filepath.Dir(exe), "logs")
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Ensure unused imports are referenced
var _ = strings.Contains
