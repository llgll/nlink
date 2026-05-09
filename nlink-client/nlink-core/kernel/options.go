package kernel

// Options 内核配置选项
type Options struct {
	ServerURL            string
	Token                string
	VirtualIP            string
	DeviceAlias          string
	MTU                  int
	Subnet               string
	EnableUDP            bool
	EnableTCP            bool
	PunchTimeout         int
	RetryInterval        int
	HeartbeatInterval    int
	HeartbeatTimeout     int
	ReconnectInterval    int
	MaxReconnectInterval int
}

// DefaultOptions 默认配置
func DefaultOptions() *Options {
	return &Options{
		MTU:                  1400,
		Subnet:               "10.200.0.0/16",
		EnableUDP:            true,
		EnableTCP:            true,
		PunchTimeout:         10,
		RetryInterval:        1800,
		HeartbeatInterval:    3,
		HeartbeatTimeout:     9,
		ReconnectInterval:    1,
		MaxReconnectInterval: 30,
	}
}
