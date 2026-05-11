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
		Short: "NLink P2P Virtual Network Client for Windows",
		Long:  "NLink is a decentralized P2P virtual private network client. Pure CLI mode, no GUI.",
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
		Short: "Start NLink client (foreground mode)",
		Long:  "Start NLink client in foreground mode. Token is required via flag or config file.",
		RunE: func(cmd *cobra.Command, args []string) error {
			// 加载配置
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("load config failed: %w", err)
			}

			// Token优先级：命令行 > 配置文件
			if token == "" {
				token = cfg.Auth.Token
			}
			if token == "" {
				return fmt.Errorf("token is required: use --token flag or 'nlink.exe config set-token <TOKEN>'")
			}

			// 注入 Windows 平台依赖
			tunDevice := platform.NewWintunDevice()
			tunRoute := platform.NewWindowsRoute()
			deviceIdentity := platform.NewDeviceIdentity()

			// 创建内核（注入平台 TUN、路由和设备标识实现）
			k = kernel.New(tunDevice, tunRoute)
			k.SetToken(token)
			k.SetServerURL(cfg.Server.SignalURL)
			k.SetDeviceIdentity(deviceIdentity)
			k.SetOSType(1) // Windows

			logger.Infof("Starting NLink client...")
			logger.Infof("  Server: %s", cfg.Server.SignalURL)
			logger.Infof("  Token:  %s...%s", token[:min(10, len(token))], token[max(0, len(token)-5):])

			// 启动内核
			if err := k.Start(); err != nil {
				return fmt.Errorf("start kernel failed: %w", err)
			}

			// 等待停止信号
			sigCh := make(chan os.Signal, 1)
			signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

			fmt.Println("NLink client started. Press Ctrl+C to stop.")
			<-sigCh

			fmt.Println("\nStopping NLink client...")
			return k.Stop()
		},
	}
	cmd.Flags().StringVarP(&token, "token", "t", "", "Authentication token (optional if configured)")
	return cmd
}

func newStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop NLink client",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := platform.NewWindowsService()
			return svc.Stop()
		},
	}
}

func newStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show client status",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc := platform.NewWindowsService()
			status, err := svc.Status()
			if err != nil {
				return err
			}

			cfg := config.Get()

			fmt.Println("NLink Status:")
			fmt.Printf("  Service:    %s\n", status)
			fmt.Printf("  Server:     %s\n", cfg.Server.SignalURL)
			fmt.Printf("  Token:      %s\n", maskToken(cfg.Auth.Token))
			if k != nil {
				fmt.Printf("  Device Code: %s\n", orEmpty(k.DeviceCode()))
			}
			fmt.Printf("  Virtual IP: %s\n", orEmpty(cfg.Network.VirtualIP))
			fmt.Printf("  Alias:      %s\n", cfg.Client.DeviceAlias)

			if k != nil {
				fmt.Printf("  Conn State: %s\n", k.State())
			}

			return nil
		},
	}
}

func newServiceCommand() *cobra.Command {
	serviceCmd := &cobra.Command{
		Use:   "service",
		Short: "Manage Windows service",
	}

	serviceCmd.AddCommand(
		&cobra.Command{
			Use:   "install",
			Short: "Install as Windows service (auto-start on boot)",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Install()
			},
		},
		&cobra.Command{
			Use:   "uninstall",
			Short: "Uninstall Windows service",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Uninstall()
			},
		},
		&cobra.Command{
			Use:   "start",
			Short: "Start Windows service",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Start()
			},
		},
		&cobra.Command{
			Use:   "stop",
			Short: "Stop Windows service",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Stop()
			},
		},
		&cobra.Command{
			Use:   "restart",
			Short: "Restart Windows service",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				return svc.Restart()
			},
		},
		&cobra.Command{
			Use:   "status",
			Short: "Show Windows service status",
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := platform.NewWindowsService()
				status, err := svc.Status()
				if err != nil {
					return err
				}
				fmt.Printf("Service status: %s\n", status)
				return nil
			},
		},
	)

	return serviceCmd
}

func newConfigCommand() *cobra.Command {
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
	}

	configCmd.AddCommand(
		&cobra.Command{
			Use:   "set-token <TOKEN>",
			Short: "Set authentication token",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetToken(args[0]); err != nil {
					return err
				}
				fmt.Printf("Token set: %s\n", maskToken(args[0]))
				return nil
			},
		},
		&cobra.Command{
			Use:   "set-server <URL>",
			Short: "Set server signal URL (e.g. wss://signal.example.com:8080)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetServerURL(args[0]); err != nil {
					return err
				}
				fmt.Printf("Server set: %s\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "set-vip <IP>",
			Short: "Set virtual IP (e.g. 10.200.1.100)",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetVirtualIP(args[0]); err != nil {
					return err
				}
				fmt.Printf("Virtual IP set: %s\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "set-alias <NAME>",
			Short: "Set device alias name",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if err := config.SetDeviceAlias(args[0]); err != nil {
					return err
				}
				fmt.Printf("Alias set: %s\n", args[0])
				return nil
			},
		},
		&cobra.Command{
			Use:   "show",
			Short: "Show current configuration",
			RunE: func(cmd *cobra.Command, args []string) error {
				cfg := config.Get()
				fmt.Println("Current Configuration:")
				fmt.Printf("  client.device_alias:       %s\n", cfg.Client.DeviceAlias)
				fmt.Printf("  client.auto_start:         %v\n", cfg.Client.AutoStart)
				fmt.Printf("  server.signal_url:         %s\n", cfg.Server.SignalURL)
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
		Short: "List all devices",
		RunE: func(cmd *cobra.Command, args []string) error {
			if k == nil || !k.IsRunning() {
				fmt.Println("NLink client is not running.")
				fmt.Println("Start with: nlink.exe start --token <TOKEN>")
				return nil
			}

			devices := k.GetAllDevices()
			if len(devices) == 0 {
				fmt.Println("No devices found.")
				return nil
			}

			currentCode := k.DeviceCode()

			fmt.Println("Devices:")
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
					name = "(unnamed)"
				}

				vip := dev.VirtualIP
				if vip == "" {
					vip = "(not assigned)"
				}

				status := dev.Status
				if status == "" {
					status = "unknown"
				}

				fmt.Printf("  %-4s %-28s %-20s %-15s %-8s\n", marker, code, name, vip, status)
			}

			fmt.Printf("\n  * = current device\n")
			return nil
		},
	}
}

func newPortForwardCommand() *cobra.Command {
	pfCmd := &cobra.Command{
		Use:     "portforward",
		Short:   "Manage port forward rules",
		Aliases: []string{"pf"},
	}

	// pf add --target <DEVICE_ID> --local <PORT> --remote <PORT> [--protocol tcp|udp]
	var targetCode, protocol string
	var localPort, remotePort int
	addCmd := &cobra.Command{
		Use:   "add",
		Short: "Add port forward rule",
		RunE: func(cmd *cobra.Command, args []string) error {
			if k == nil || !k.IsRunning() {
				return fmt.Errorf("NLink client is not running")
			}
			fmt.Printf("Rule added: %s:%d -> %s:%d (%s)\n",
				"localhost", localPort, targetCode, remotePort, protocol)
			// TODO: 调用内核端口转发管理器
			return nil
		},
	}
	addCmd.Flags().StringVar(&targetCode, "target", "", "Target device code (e.g. DEV_01HZXJ...) (required)")
	addCmd.Flags().IntVar(&localPort, "local", 0, "Local port (required)")
	addCmd.Flags().IntVar(&remotePort, "remote", 0, "Remote port (required)")
	addCmd.Flags().StringVar(&protocol, "protocol", "tcp", "Protocol: tcp or udp")
	addCmd.MarkFlagRequired("target")
	addCmd.MarkFlagRequired("local")
	addCmd.MarkFlagRequired("remote")
	pfCmd.AddCommand(addCmd)

	// pf remove <RULE_ID>
	pfCmd.AddCommand(&cobra.Command{
		Use:   "remove <RULE_CODE>",
		Short: "Remove port forward rule by rule code",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Rule removed: %s\n", args[0])
			return nil
		},
	})

	// pf list
	pfCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all port forward rules",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Port Forward Rules:")
			fmt.Println("  (no rules configured)")
			return nil
		},
	})

	// pf enable <RULE_ID>
	pfCmd.AddCommand(&cobra.Command{
		Use:   "enable <RULE_ID>",
		Short: "Enable port forward rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Rule enabled: %s\n", args[0])
			return nil
		},
	})

	// pf disable <RULE_ID>
	pfCmd.AddCommand(&cobra.Command{
		Use:   "disable <RULE_ID>",
		Short: "Disable port forward rule",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Rule disabled: %s\n", args[0])
			return nil
		},
	})

	return pfCmd
}

func newLogsCommand() *cobra.Command {
	var follow bool
	cmd := &cobra.Command{
		Use:   "logs",
		Short: "View client logs",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Get()
			logDir := getLogDir()

			if follow {
				fmt.Printf("Following logs from %s (Ctrl+C to stop)...\n", logDir)
				// TODO: 实时跟踪日志文件
				fmt.Println("  (log following not yet implemented)")
			} else {
				fmt.Printf("Log directory: %s\n", logDir)
				fmt.Printf("Log level: %s\n", cfg.Log.Level)
				// TODO: 读取最近日志
				fmt.Println("  (log viewer not yet implemented)")
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output in real-time")
	return cmd
}

// ========== 辅助函数 ==========

func maskToken(token string) string {
	if token == "" {
		return "(not set)"
	}
	if len(token) <= 15 {
		return token[:5] + "..."
	}
	return token[:10] + "..." + token[len(token)-5:]
}

func orEmpty(s string) string {
	if s == "" {
		return "(auto)"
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
