package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewRootCommand 创建根命令
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "nlink",
		Short: "NLink P2P Virtual Network Client for Linux",
		Long:  "NLink is a decentralized P2P virtual private network client. Pure CLI mode.",
	}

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

func newStartCommand() *cobra.Command {
	var token string
	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start NLink client (foreground mode)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if token == "" {
				return fmt.Errorf("token is required: use --token flag")
			}
			fmt.Printf("Starting NLink with token: %s...%s\n", token[:10], token[len(token)-5:])
			return nil
		},
	}
	cmd.Flags().StringVarP(&token, "token", "t", "", "Authentication token")
	return cmd
}

func newStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop NLink client",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Stopping NLink...")
			return nil
		},
	}
}

func newStatusCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show client status",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("NLink Status:")
			fmt.Println("  State:      Disconnected")
			fmt.Println("  NAT Type:   Unknown")
			fmt.Println("  Virtual IP: N/A")
			fmt.Println("  Devices:    0 online")
			return nil
		},
	}
}

func newServiceCommand() *cobra.Command {
	serviceCmd := &cobra.Command{
		Use:   "service",
		Short: "Manage systemd service",
	}
	serviceCmd.AddCommand(
		&cobra.Command{Use: "install", Short: "Install systemd service", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Service installed"); return nil }},
		&cobra.Command{Use: "uninstall", Short: "Uninstall service", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Service uninstalled"); return nil }},
		&cobra.Command{Use: "start", Short: "Start service", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Service started"); return nil }},
		&cobra.Command{Use: "stop", Short: "Stop service", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Service stopped"); return nil }},
		&cobra.Command{Use: "restart", Short: "Restart service", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Service restarted"); return nil }},
		&cobra.Command{Use: "status", Short: "Service status", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Service status: stopped"); return nil }},
	)
	return serviceCmd
}

func newConfigCommand() *cobra.Command {
	configCmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
	}
	configCmd.AddCommand(
		&cobra.Command{Use: "set-token", Short: "Set authentication token", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Token set"); return nil }},
		&cobra.Command{Use: "set-server", Short: "Set server URL", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { fmt.Printf("Server set: %s\n", args[0]); return nil }},
		&cobra.Command{Use: "set-vip", Short: "Set virtual IP", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { fmt.Printf("Virtual IP set: %s\n", args[0]); return nil }},
		&cobra.Command{Use: "set-alias", Short: "Set device alias", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { fmt.Printf("Alias set: %s\n", args[0]); return nil }},
		&cobra.Command{Use: "show", Short: "Show configuration", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Current configuration:"); return nil }},
	)
	return configCmd
}

func newDeviceCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "devices",
		Short: "List online devices",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Online Devices:")
			fmt.Println("  (none)")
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
	pfCmd.AddCommand(
		&cobra.Command{Use: "add", Short: "Add rule", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Rule added"); return nil }},
		&cobra.Command{Use: "remove", Short: "Remove rule", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { fmt.Printf("Rule %s removed\n", args[0]); return nil }},
		&cobra.Command{Use: "list", Short: "List rules", RunE: func(cmd *cobra.Command, args []string) error { fmt.Println("Port Forward Rules:"); return nil }},
		&cobra.Command{Use: "enable", Short: "Enable rule", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { fmt.Printf("Rule %s enabled\n", args[0]); return nil }},
		&cobra.Command{Use: "disable", Short: "Disable rule", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error { fmt.Printf("Rule %s disabled\n", args[0]); return nil }},
	)
	return pfCmd
}

func newLogsCommand() *cobra.Command {
	var follow bool
	cmd := &cobra.Command{
		Use:   "logs",
		Short: "View client logs",
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Println("Logs:")
			fmt.Println("  (no logs)")
			return nil
		},
	}
	cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output")
	return cmd
}
