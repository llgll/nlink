package config

import (
	"time"

	"github.com/spf13/viper"
)

// setDefaults registers all default configuration values with viper.
func setDefaults(v *viper.Viper) {
	// Server defaults
	v.SetDefault("server.port", 8081)
	v.SetDefault("server.http_port", 8082)
	v.SetDefault("server.name", "nlink-server")
	v.SetDefault("server.version", "1.0.0")

	// Network defaults
	v.SetDefault("network.quic_port", 8080)
	v.SetDefault("network.idle_timeout", 60*time.Second)
	v.SetDefault("network.max_connections", 2000)
	v.SetDefault("network.tls.cert_file", "./certs/server.crt")
	v.SetDefault("network.tls.key_file", "./certs/server.key")

	// Worker pool defaults
	v.SetDefault("worker_pool.worker_count", 30)
	v.SetDefault("worker_pool.queue_capacity", 1500)
	v.SetDefault("worker_pool.task_timeout", 3*time.Second)

	// Database defaults
	v.SetDefault("database.driver", "mysql")
	v.SetDefault("database.host", "127.0.0.1")
	v.SetDefault("database.port", 3306)
	v.SetDefault("database.database", "nlink_db")
	v.SetDefault("database.username", "nlink")
	v.SetDefault("database.password", "")
	v.SetDefault("database.max_open_conns", 50)
	v.SetDefault("database.max_idle_conns", 20)
	v.SetDefault("database.conn_max_lifetime", 300*time.Second)

	// Cache defaults
	v.SetDefault("cache.heartbeat_timeout", 9*time.Second)
	v.SetDefault("cache.ip_recycle_interval", 30*time.Minute)

	// User defaults
	v.SetDefault("user.max_devices", 10)
	v.SetDefault("user.token_default_permanent", true)

	// P2P defaults
	v.SetDefault("p2p.hole_punch_timeout", 10*time.Second)
	v.SetDefault("p2p.max_retry", 3)
	v.SetDefault("p2p.on_demand", true)

	// Relay defaults
	v.SetDefault("relay.enable", true)
	v.SetDefault("relay.bandwidth_limit", "10Mbps")
	v.SetDefault("relay.limit_per_user", true)

	// Port forward defaults
	v.SetDefault("port_forward.enable", true)
	v.SetDefault("port_forward.max_rules_per_user", 50)
	v.SetDefault("port_forward.max_conns_per_rule", 100)
	v.SetDefault("port_forward.batch_punch.enabled", true)
	v.SetDefault("port_forward.batch_punch.max_concurrent", 5)
	v.SetDefault("port_forward.batch_punch.punch_timeout", 10*time.Second)
	v.SetDefault("port_forward.batch_punch.punch_retry", 3)
	v.SetDefault("port_forward.batch_punch.retry_interval", 30*time.Second)
	v.SetDefault("port_forward.quic.max_idle_timeout", 300*time.Second)
	v.SetDefault("port_forward.quic.max_stream_per_conn", 100)
	v.SetDefault("port_forward.quic.keep_alive_period", 10*time.Second)
	v.SetDefault("port_forward.quic.handshake_timeout", 10*time.Second)
	v.SetDefault("port_forward.quic.max_incoming_streams", 100)
	v.SetDefault("port_forward.tunnel.heartbeat_interval", 15*time.Second)
	v.SetDefault("port_forward.tunnel.heartbeat_timeout", 45*time.Second)
	v.SetDefault("port_forward.tunnel.idle_timeout", 300*time.Second)
	v.SetDefault("port_forward.tunnel.reconnect_interval", 10*time.Second)
	v.SetDefault("port_forward.tunnel.max_reconnect", 5)
	v.SetDefault("port_forward.conn_idle_timeout", 300*time.Second)

	// Log defaults
	v.SetDefault("log.level", "info")
	v.SetDefault("log.output", "./logs/server.log")
	v.SetDefault("log.max_size", 100)
	v.SetDefault("log.max_backups", 10)
	v.SetDefault("log.max_age", 30)
	v.SetDefault("log.compress", true)
}

// DefaultConfig returns a Config populated with default values.
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:     8081,
			HTTPPort: 8082,
			Name:     "nlink-server",
			Version:  "1.0.0",
		},
		Network: NetworkConfig{
			QUICPort:       8080,
			IdleTimeout:    60 * time.Second,
			MaxConnections: 2000,
			TLS: TLSConfig{
				CertFile: "./certs/server.crt",
				KeyFile:  "./certs/server.key",
			},
		},
		WorkerPool: WorkerPoolConfig{
			WorkerCount:   30,
			QueueCapacity: 1500,
			TaskTimeout:   3 * time.Second,
		},
		Database: DatabaseConfig{
			Driver:          "mysql",
			Host:            "127.0.0.1",
			Port:            3306,
			Database:        "nlink_db",
			Username:        "nlink",
			Password:        "",
			MaxOpenConns:    50,
			MaxIdleConns:    20,
			ConnMaxLifetime: 300 * time.Second,
		},
		Cache: CacheConfig{
			HeartbeatTimeout:  9 * time.Second,
			IPRecycleInterval: 30 * time.Minute,
		},
		User: UserConfig{
			MaxDevices:            10,
			TokenDefaultPermanent: true,
		},
		P2P: P2PConfig{
			HolePunchTimeout: 10 * time.Second,
			MaxRetry:         3,
			OnDemand:         true,
		},
		Relay: RelayConfig{
			Enable:         true,
			BandwidthLimit: "10Mbps",
			LimitPerUser:   true,
		},
		PortForward: PortForwardConfig{
			Enable:          true,
			MaxRulesPerUser: 50,
			MaxConnsPerRule: 100,
			BatchPunch: BatchPunchConfig{
				Enabled:       true,
				MaxConcurrent: 5,
				PunchTimeout:  10 * time.Second,
				PunchRetry:    3,
				RetryInterval: 30 * time.Second,
			},
			QUIC: PortForwardQUIC{
				MaxIdleTimeout:     300 * time.Second,
				MaxStreamPerConn:   100,
				KeepAlivePeriod:    10 * time.Second,
				HandshakeTimeout:   10 * time.Second,
				MaxIncomingStreams: 100,
			},
			Tunnel: TunnelConfig{
				HeartbeatInterval: 15 * time.Second,
				HeartbeatTimeout:  45 * time.Second,
				IdleTimeout:       300 * time.Second,
				ReconnectInterval: 10 * time.Second,
				MaxReconnect:      5,
			},
			ConnIdleTimeout: 300 * time.Second,
		},
		Log: LogConfig{
			Level:      "info",
			Output:     "./logs/server.log",
			MaxSize:    100,
			MaxBackups: 10,
			MaxAge:     30,
			Compress:   true,
		},
	}
}
