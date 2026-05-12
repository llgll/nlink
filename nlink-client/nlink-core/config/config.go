package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config 全局配置
type Config struct {
	Client  ClientConfig  `yaml:"client"`
	Server  ServerConfig  `yaml:"server"`
	Auth    AuthConfig    `yaml:"auth"`
	Network NetworkConfig `yaml:"network"`
	P2P     P2PConfig     `yaml:"p2p"`
	Crypto  CryptoConfig  `yaml:"crypto"`
	Log     LogConfig     `yaml:"log"`
}

// ClientConfig 客户端配置
type ClientConfig struct {
	DeviceAlias string `yaml:"device_alias"`
	AutoStart   bool   `yaml:"auto_start"`
}

// ServerConfig 服务端配置
type ServerConfig struct {
	QuicURL              string `yaml:"quic_url"`
	HttpURL              string `yaml:"http_url"`
	ReconnectInterval    int    `yaml:"reconnect_interval"`
	MaxReconnectInterval int    `yaml:"max_reconnect_interval"`
}

// AuthConfig 认证配置
type AuthConfig struct {
	Token string `yaml:"token"`
}

// NetworkConfig 网络配置
type NetworkConfig struct {
	VirtualIP string `yaml:"virtual_ip"`
	Subnet    string `yaml:"subnet"`
	MTU       int    `yaml:"mtu"`
}

// P2PConfig P2P配置
type P2PConfig struct {
	EnableUDP     bool `yaml:"enable_udp"`
	EnableTCP     bool `yaml:"enable_tcp"`
	PunchTimeout  int  `yaml:"punch_timeout"`
	RetryInterval int  `yaml:"retry_interval"`
}

// CryptoConfig 加密配置
type CryptoConfig struct {
	KeyRotationInterval int `yaml:"key_rotation_interval"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `yaml:"level"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Client: ClientConfig{
			DeviceAlias: "nlink-device",
			AutoStart:   true,
		},
		Server: ServerConfig{
			QuicURL:              "quic://v-nlink.com:8080",
			HttpURL:              "http://v-nlink.com:8082",
			ReconnectInterval:    1,
			MaxReconnectInterval: 30,
		},
		Network: NetworkConfig{
			Subnet: "10.200.0.0/16",
			MTU:    1400,
		},
		P2P: P2PConfig{
			EnableUDP:     true,
			EnableTCP:     true,
			PunchTimeout:  10,
			RetryInterval: 1800,
		},
		Crypto: CryptoConfig{
			KeyRotationInterval: 3600,
		},
		Log: LogConfig{
			Level:      "info",
			MaxSize:    100,
			MaxBackups: 3,
			MaxAge:     30,
		},
	}
}

var (
	globalConfig *Config
	configPath   string
	mu           sync.RWMutex
)

// SetConfigPath 设置配置文件路径
func SetConfigPath(path string) {
	mu.Lock()
	defer mu.Unlock()
	configPath = path
}

// Load 加载配置文件
func Load() (*Config, error) {
	mu.Lock()
	defer mu.Unlock()

	if globalConfig != nil {
		return globalConfig, nil
	}

	if configPath == "" {
		configPath = "config.yaml"
	}

	cfg := DefaultConfig()

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			globalConfig = cfg
			return cfg, nil
		}
		return nil, fmt.Errorf("读取配置失败: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置失败: %w", err)
	}

	globalConfig = cfg
	return cfg, nil
}

// Save 保存配置到文件
func Save() error {
	mu.Lock()
	defer mu.Unlock()

	if globalConfig == nil {
		return fmt.Errorf("配置未加载")
	}

	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}

	data, err := yaml.Marshal(globalConfig)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	return os.WriteFile(configPath, data, 0644)
}

// Get 获取当前配置
func Get() *Config {
	mu.RLock()
	defer mu.RUnlock()

	if globalConfig == nil {
		return DefaultConfig()
	}
	return globalConfig
}

// SetToken 设置Token
func SetToken(token string) error {
	cfg := Get()
	cfg.Auth.Token = token
	mu.Lock()
	globalConfig = cfg
	mu.Unlock()
	return Save()
}

// SetServerURL 设置服务端地址（兼容旧接口，设置 QuicURL）
func SetServerURL(url string) error {
	return SetQuicURL(url)
}

// SetQuicURL 设置 QUIC 信令地址
func SetQuicURL(url string) error {
	cfg := Get()
	cfg.Server.QuicURL = url
	mu.Lock()
	globalConfig = cfg
	mu.Unlock()
	return Save()
}

// SetHttpURL 设置 HTTP API 地址
func SetHttpURL(url string) error {
	cfg := Get()
	cfg.Server.HttpURL = url
	mu.Lock()
	globalConfig = cfg
	mu.Unlock()
	return Save()
}

// SetVirtualIP 设置虚拟IP
func SetVirtualIP(ip string) error {
	cfg := Get()
	cfg.Network.VirtualIP = ip
	mu.Lock()
	globalConfig = cfg
	mu.Unlock()
	return Save()
}

// SetDeviceAlias 设置设备别名
func SetDeviceAlias(alias string) error {
	cfg := Get()
	cfg.Client.DeviceAlias = alias
	mu.Lock()
	globalConfig = cfg
	mu.Unlock()
	return Save()
}
