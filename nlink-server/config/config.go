package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config is the top-level application configuration.
type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Network     NetworkConfig     `mapstructure:"network"`
	WorkerPool  WorkerPoolConfig  `mapstructure:"worker_pool"`
	Database    DatabaseConfig    `mapstructure:"database"`
	Cache       CacheConfig       `mapstructure:"cache"`
	User        UserConfig        `mapstructure:"user"`
	P2P         P2PConfig         `mapstructure:"p2p"`
	Relay       RelayConfig       `mapstructure:"relay"`
	PortForward PortForwardConfig `mapstructure:"port_forward"`
	Log         LogConfig         `mapstructure:"log"`
}

// ServerConfig holds basic server information.
type ServerConfig struct {
	Port     int    `mapstructure:"port"`
	HTTPPort int    `mapstructure:"http_port"`
	Name     string `mapstructure:"name"`
	Version  string `mapstructure:"version"`
}

// NetworkConfig holds QUIC network configuration.
type NetworkConfig struct {
	QUICPort       int           `mapstructure:"quic_port"`
	IdleTimeout    time.Duration `mapstructure:"idle_timeout"`
	MaxConnections int           `mapstructure:"max_connections"`
	TLS            TLSConfig     `mapstructure:"tls"`
}

// TLSConfig holds TLS certificate paths.
type TLSConfig struct {
	CertFile string `mapstructure:"cert_file"`
	KeyFile  string `mapstructure:"key_file"`
}

// WorkerPoolConfig holds worker pool configuration.
type WorkerPoolConfig struct {
	WorkerCount   int           `mapstructure:"worker_count"`
	QueueCapacity int           `mapstructure:"queue_capacity"`
	TaskTimeout   time.Duration `mapstructure:"task_timeout"`
}

// DatabaseConfig holds database connection configuration.
type DatabaseConfig struct {
	Driver          string        `mapstructure:"driver"`
	Host            string        `mapstructure:"host"`
	Port            int           `mapstructure:"port"`
	Database        string        `mapstructure:"database"`
	Username        string        `mapstructure:"username"`
	Password        string        `mapstructure:"password"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// DSN returns the Data Source Name for database connection.
func (d DatabaseConfig) DSN() string {
	switch d.Driver {
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
			d.Username, d.Password, d.Host, d.Port, d.Database)
	case "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			d.Host, d.Port, d.Username, d.Password, d.Database)
	default:
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", d.Username, d.Password, d.Host, d.Port, d.Database)
	}
}

// CacheConfig holds cache expiration configuration.
type CacheConfig struct {
	HeartbeatTimeout  time.Duration `mapstructure:"heartbeat_timeout"`
	IPRecycleInterval time.Duration `mapstructure:"ip_recycle_interval"`
}

// UserConfig holds user-related limits.
type UserConfig struct {
	MaxDevices            int  `mapstructure:"max_devices"`
	TokenDefaultPermanent bool `mapstructure:"token_default_permanent"`
}

// P2PConfig holds P2P hole-punching configuration.
type P2PConfig struct {
	HolePunchTimeout time.Duration `mapstructure:"hole_punch_timeout"`
	MaxRetry         int           `mapstructure:"max_retry"`
	OnDemand         bool          `mapstructure:"on_demand"`
}

// RelayConfig holds relay server configuration.
type RelayConfig struct {
	Enable         bool   `mapstructure:"enable"`
	BandwidthLimit string `mapstructure:"bandwidth_limit"`
	LimitPerUser   bool   `mapstructure:"limit_per_user"`
}

// PortForwardConfig holds port forwarding configuration.
type PortForwardConfig struct {
	Enable          bool             `mapstructure:"enable"`
	MaxRulesPerUser int              `mapstructure:"max_rules_per_user"`
	MaxConnsPerRule int              `mapstructure:"max_conns_per_rule"`
	BatchPunch      BatchPunchConfig `mapstructure:"batch_punch"`
	QUIC            PortForwardQUIC  `mapstructure:"quic"`
	Tunnel          TunnelConfig     `mapstructure:"tunnel"`
	ConnIdleTimeout time.Duration    `mapstructure:"conn_idle_timeout"`
}

// BatchPunchConfig holds batch hole-punching settings.
type BatchPunchConfig struct {
	Enabled       bool          `mapstructure:"enabled"`
	MaxConcurrent int           `mapstructure:"max_concurrent"`
	PunchTimeout  time.Duration `mapstructure:"punch_timeout"`
	PunchRetry    int           `mapstructure:"punch_retry"`
	RetryInterval time.Duration `mapstructure:"retry_interval"`
}

// PortForwardQUIC holds QUIC-specific port forward settings.
type PortForwardQUIC struct {
	MaxIdleTimeout     time.Duration `mapstructure:"max_idle_timeout"`
	MaxStreamPerConn   int           `mapstructure:"max_stream_per_conn"`
	KeepAlivePeriod    time.Duration `mapstructure:"keep_alive_period"`
	HandshakeTimeout   time.Duration `mapstructure:"handshake_timeout"`
	MaxIncomingStreams int           `mapstructure:"max_incoming_streams"`
}

// TunnelConfig holds tunnel connection settings.
type TunnelConfig struct {
	HeartbeatInterval time.Duration `mapstructure:"heartbeat_interval"`
	HeartbeatTimeout  time.Duration `mapstructure:"heartbeat_timeout"`
	IdleTimeout       time.Duration `mapstructure:"idle_timeout"`
	ReconnectInterval time.Duration `mapstructure:"reconnect_interval"`
	MaxReconnect      int           `mapstructure:"max_reconnect"`
}

// LogConfig holds logging configuration.
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Output     string `mapstructure:"output"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxBackups int    `mapstructure:"max_backups"`
	MaxAge     int    `mapstructure:"max_age"`
	Compress   bool   `mapstructure:"compress"`
}

var globalConfig *Config

// Load reads the configuration from the given file path using viper
// and unmarshals it into a Config struct.
func Load(configPath string) (*Config, error) {
	v := viper.New()

	// Set defaults first
	setDefaults(v)

	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")

	// Enable environment variable override
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	globalConfig = cfg
	return cfg, nil
}

// Get returns the global configuration. Panics if Load has not been called.
func Get() *Config {
	if globalConfig == nil {
		panic("config not loaded: call config.Load() first")
	}
	return globalConfig
}

// MustLoad is like Load but panics on error.
func MustLoad(configPath string) *Config {
	cfg, err := Load(configPath)
	if err != nil {
		panic(fmt.Sprintf("failed to load config: %v", err))
	}
	return cfg
}
