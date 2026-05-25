# P2P去中心化虚拟网络系统技术设计文档

Feature Name: p2p-mesh-network
Updated: 2026-05-25

## Description

P2P去中心化虚拟网络系统是一个基于Go语言开发的分布式网络解决方案，专为小规模(10-100节点)部署设计。该系统通过创建TUN虚拟网卡实现节点间的直接通信，支持NAT穿透、连接多路复用和安全加密。系统采用分层架构设计，分为核心层、服务层和管理层，各层职责清晰，便于扩展和维护。

## Architecture

### 系统整体架构

```mermaid
graph TB
    subgraph Management["管理层(Management)"]
        CLI["CLI工具"]
        API["REST API"]
        MONITOR["监控/日志"]
    end

    subgraph Services["服务层(Services)"]
        PORTFWD["端口转发服务"]
        DISCOVERY["节点发现服务"]
        CONFIG["配置管理"]
        DNS["虚拟DNS"]
        ACL["访问控制"]
        CONNPOOL["连接池管理"]
    end

    subgraph Core["核心层(Core)"]
        TUN["TUN虚拟网卡"]
        P2PCONN["P2P连接管理"]
        ICE["NAT穿透(ICE)"]
        QUIC["多路复用(QUIC)"]
        WIREGUARD["安全/加密"]
        SIGNAL["信令客户端"]
        ROUTING["路由管理"]
    end

    subgraph External["外部依赖"]
        STUN["STUN服务器"]
        TURN["TURN服务器"]
        SIGNAL_S["信令服务器"]
    end

    CLI --> CONFIG
    CLI --> PORTFWD
    CLI --> DISCOVERY
    API --> CONFIG
    API --> PORTFWD
    API --> MONITOR

    PORTFWD --> P2PCONN
    DISCOVERY --> SIGNAL
    CONFIG --> TUN
    CONFIG --> WIREGUARD
    ACL --> P2PCONN
    CONNPOOL --> P2PCONN

    TUN --> ROUTING
    P2PCONN --> ICE
    P2PCONN --> QUIC
    P2PCONN --> WIREGUARD
    ROUTING --> P2PCONN

    ICE --> STUN
    ICE --> TURN
    SIGNAL --> SIGNAL_S
```

### 数据流架构

```mermaid
sequenceDiagram
    participant A as 节点A
    participant TUN as TUN设备
    participant ROUTER as 路由管理
    participant WG as WireGuard
    participant QUIC as QUIC连接
    participant ICE as ICE框架
    participant B as 节点B
    participant SIGNAL as 信令服务器

    Note over A,B: 连接建立阶段
    A->>SIGNAL: 发送连接请求(节点ID)
    SIGNAL->>B: 转发连接请求
    B->>SIGNAL: 发送ICE候选地址
    SIGNAL->>A: 转发ICE候选地址
    A->>ICE: 收集本地候选地址
    ICE->>ICE: NAT穿透探测
    A->>B: 尝试P2P直连

    Note over A,B: 数据传输阶段
    Application->>TUN: 发送数据包(目标虚拟IP)
    TUN->>ROUTER: 查询路由表
    ROUTER->>WG: 加密数据包
    WG->>QUIC: 封装到QUIC流
    QUIC->>B: 通过P2P连接发送
    B->>B: 解密并处理
```

## Components and Interfaces

### Core Layer - 核心层

#### 1. TUN虚拟网卡模块 (tun)

负责创建和管理TUN虚拟网卡设备，处理IP数据包的收发。

```go
package tun

import "net"

// Interface TUN设备接口
type Interface interface {
    // Read 从TUN设备读取数据包
    Read(buf []byte) (int, error)
    
    // Write 向TUN设备写入数据包
    Write(buf []byte) (int, error)
    
    // Close 关闭TUN设备
    Close() error
    
    // Name 返回TUN设备名称
    Name() string
    
    // MTU 返回TUN设备MTU
    MTU() int
    
    // SetMTU 设置TUN设备MTU
    SetMTU(mtu int) error
}

// Config TUN设备配置
type Config struct {
    Name    string      // 设备名称
    MTU     int         // MTU大小(默认1420)
    IPv4    net.IPNet   // IPv4地址配置
    IPv6    net.IPNet   // IPv6地址配置(可选)
    Persist bool        // 是否持久化设备
}

// New 创建TUN设备
func New(cfg Config) (Interface, error)
```

#### 2. P2P连接管理 (p2p)

管理节点间的P2P连接生命周期，包括连接建立、维护和断开。

```go
package p2p

import (
    "context"
    "net"
    "time"
)

// Connection P2P连接接口
type Connection interface {
    // ID 返回连接唯一标识
    ID() string
    
    // PeerID 返回对端节点ID
    PeerID() string
    
    // VirtualIP 返回对端虚拟IP
    VirtualIP() net.IP
    
    // LocalAddr 返回本地地址
    LocalAddr() net.Addr
    
    // RemoteAddr 返回远程地址
    RemoteAddr() net.Addr
    
    // OpenStream 打开新的数据流
    OpenStream() (Stream, error)
    
    // AcceptStream 接受新的数据流
    AcceptStream() (Stream, error)
    
    // Close 关闭连接
    Close() error
    
    // IsClosed 返回连接是否已关闭
    IsClosed() bool
    
    // Latency 返回连接延迟
    Latency() time.Duration
    
    // Stats 返回连接统计信息
    Stats() ConnectionStats
}

// Stream 数据流接口
type Stream interface {
    net.Conn
    // StreamID 返回流ID
    StreamID() uint64
}

// ConnectionStats 连接统计信息
type ConnectionStats struct {
    BytesSent     uint64
    BytesReceived uint64
    PacketsSent   uint64
    PacketsReceived uint64
    LatencyMs     int64
    EstablishedAt time.Time
}

// Manager P2P连接管理器
type Manager interface {
    // Connect 连接到指定节点
    Connect(ctx context.Context, peerID string) (Connection, error)
    
    // GetConnection 获取指定节点的连接
    GetConnection(peerID string) (Connection, error)
    
    // GetAllConnections 获取所有连接
    GetAllConnections() []Connection
    
    // CloseConnection 关闭指定连接
    CloseConnection(peerID string) error
    
    // SetHandler 设置新连接处理器
    SetHandler(handler ConnectionHandler)
    
    // Start 启动管理器
    Start() error
    
    // Stop 停止管理器
    Stop() error
}

// ConnectionHandler 新连接处理器
type ConnectionHandler func(conn Connection)

// Config P2P配置
type Config struct {
    ListenAddr      string        // 监听地址
    PrivateKey      []byte        // 私钥
    MaxConnections  int           // 最大连接数
    ConnectTimeout  time.Duration // 连接超时
    IdleTimeout     time.Duration // 空闲超时
}

// NewManager 创建P2P连接管理器
func NewManager(cfg Config) Manager
```

#### 3. NAT穿透模块 (ice)

使用ICE框架实现NAT穿透，收集和测试连接候选地址。

```go
package ice

import (
    "context"
    "time"
)

// Agent ICE代理接口
type Agent interface {
    // Start 启动ICE代理
    Start() error
    
    // Stop 停止ICE代理
    Stop() error
    
    // AddRemoteCandidate 添加远程候选地址
    AddRemoteCandidate(candidate Candidate) error
    
    // GetLocalCandidates 获取本地候选地址列表
    GetLocalCandidates() []Candidate
    
    // GetSelectedPair 获取选中的候选地址对
    GetSelectedPair() (*CandidatePair, error)
    
    // OnCandidate 设置候选地址回调
    OnCandidate(handler CandidateHandler)
    
    // OnConnectionStateChange 设置连接状态变更回调
    OnConnectionStateChange(handler ConnectionStateHandler)
}

// Candidate 候选地址
type Candidate struct {
    Type      CandidateType  // 候选类型(Host/Relay/Reflexive)
    Protocol  string         // 协议(udp/tcp)
    Address   string         // 地址
    Port      int            // 端口
    Priority  uint32         // 优先级
    Foundation string        // 基础标识
}

// CandidateType 候选地址类型
type CandidateType int

const (
    HostCandidate      CandidateType = 0  // 主机候选
    ServerReflexive    CandidateType = 1  // 服务器反射候选
    PeerReflexive      CandidateType = 2  // 对等反射候选
    RelayCandidate     CandidateType = 3  // 中继候选
)

// CandidatePair 候选地址对
type CandidatePair struct {
    Local    Candidate    // 本地候选
    Remote   Candidate    // 远程候选
    Priority uint64       // 优先级
    State    PairState     // 状态
}

// PairState 候选对状态
type PairState int

const (
    PairFrozen    PairState = 0
    PairWaiting   PairState = 1
    PairInProgress PairState = 2
    PairFailed    PairState = 3
    PairSucceeded PairState = 4
)

// CandidateHandler 候选地址处理器
type CandidateHandler func(candidate Candidate)

// ConnectionStateHandler 连接状态处理器
type ConnectionStateHandler func(state ConnectionState)

// ConnectionState 连接状态
type ConnectionState int

const (
    ConnectionNew          ConnectionState = 0
    ConnectionChecking     ConnectionState = 1
    ConnectionConnected    ConnectionState = 2
    ConnectionCompleted    ConnectionState = 3
    ConnectionFailed       ConnectionState = 4
    ConnectionDisconnected ConnectionState = 5
    ConnectionClosed       ConnectionState = 6
)

// Config ICE配置
type Config struct {
    STUNServers    []string      // STUN服务器列表
    TURNServers    []TURNServer  // TURN服务器列表
    Multiplicity   int           // 并发候选数
    MaxAttempts    int           // 最大尝试次数
    Timeout        time.Duration // 超时时间
}

// TURNServer TURN服务器配置
type TURNServer struct {
    Address  string // 服务器地址
    Username string // 用户名
    Password string // 密码
}

// NewAgent 创建ICE代理
func NewAgent(cfg Config) Agent
```

#### 4. 多路复用模块 (quic)

基于QUIC协议实现连接多路复用，支持多个独立数据流。

```go
package quic

import (
    "context"
    "crypto/tls"
    "net"
)

// Connection QUIC连接接口
type Connection interface {
    // OpenStream 打开新数据流
    OpenStream() (Stream, error)
    
    // OpenStreamSync 同步打开新数据流
    OpenStreamSync(ctx context.Context) (Stream, error)
    
    // AcceptStream 接受新数据流
    AcceptStream() (Stream, error)
    
    // AcceptStreamSync 同步接受新数据流
    AcceptStreamSync(ctx context.Context) (Stream, error)
    
    // CloseWithError 带错误码关闭连接
    CloseWithError(code ApplicationErrorCode, msg string) error
    
    // LocalAddr 返回本地地址
    LocalAddr() net.Addr
    
    // RemoteAddr 返回远程地址
    RemoteAddr() net.Addr
    
    // ConnectionState 返回连接状态
    ConnectionState() ConnectionState
}

// Stream QUIC数据流接口
type Stream interface {
    // StreamID 返回流ID
    StreamID() int64
    
    // Read 读取数据
    Read([]byte) (int, error)
    
    // Write 写入数据
    Write([]byte) (int, error)
    
    // Close 关闭流
    Close() error
    
    // SetReadDeadline 设置读取超时
    SetReadDeadline(t time.Time) error
    
    // SetWriteDeadline 设置写入超时
    SetWriteDeadline(t time.Time) error
    
    // CancelRead 取消读取
    CancelRead(errorCode StreamErrorCode)
    
    // CancelWrite 取消写入
    CancelWrite(errorCode StreamErrorCode)
}

// ConnectionState 连接状态
type ConnectionState struct {
    SupportsDatagrams bool
    Version           uint32
}

// ApplicationErrorCode 应用层错误码
type ApplicationErrorCode uint64

// StreamErrorCode 流错误码
type StreamErrorCode uint64

// Config QUIC配置
type Config struct {
    TLSConfig        *tls.Config    // TLS配置
    MaxIncomingStreams int64       // 最大入站流数
    MaxIncomingUniStreams int64    // 最大入站单向流数
    MaxStreamReadBufferSize uint64 // 最大流读取缓冲区
    MaxStreamWriteBufferSize uint64 // 最大流写入缓冲区
    EnableDatagrams  bool           // 启用数据报支持
}

// Listener QUIC监听器
type Listener interface {
    // Accept 接受新连接
    Accept() (Connection, error)
    
    // AcceptSync 同步接受新连接
    AcceptSync(ctx context.Context) (Connection, error)
    
    // Close 关闭监听器
    Close() error
    
    // Addr 返回监听地址
    Addr() net.Addr
}

// Listen 创建QUIC监听器
func Listen(addr string, config *Config) (Listener, error)

// Dial 建立QUIC连接
func Dial(ctx context.Context, addr string, config *Config) (Connection, error)

// DialAddr 通过地址建立QUIC连接
func DialAddr(ctx context.Context, addr string, config *Config) (Connection, error)
```

#### 5. 安全加密模块 (wireguard)

实现WireGuard协议，提供高性能加密通信。

```go
package wireguard

import (
    "net"
    "time"
)

// Device WireGuard设备接口
type Device interface {
    // PrivateKey 返回设备私钥
    PrivateKey() PrivateKey
    
    // PublicKey 返回设备公钥
    PublicKey() PublicKey
    
    // SetPrivateKey 设置设备私钥
    SetPrivateKey(key PrivateKey) error
    
    // AddPeer 添加对端节点
    AddPeer(cfg PeerConfig) error
    
    // RemovePeer 移除对端节点
    RemovePeer(publicKey PublicKey) error
    
    // GetPeer 获取对端节点配置
    GetPeer(publicKey PublicKey) (*PeerConfig, error)
    
    // GetAllPeers 获取所有对端节点
    GetAllPeers() []PeerConfig
    
    // SetListenPort 设置监听端口
    SetListenPort(port int) error
    
    // GetListenPort 获取监听端口
    GetListenPort() int
    
    // Up 启动设备
    Up() error
    
    // Down 停止设备
    Down() error
    
    // IsUp 返回设备是否已启动
    IsUp() bool
    
    // Stats 返回设备统计信息
    Stats() DeviceStats
}

// PrivateKey 私钥(32字节)
type PrivateKey [32]byte

// PublicKey 公钥(32字节)
type PublicKey [32]byte

// PeerConfig 对端节点配置
type PeerConfig struct {
    PublicKey           PublicKey         // 公钥
    PresharedKey        *[32]byte         // 预共享密钥
    Endpoint            *net.UDPAddr      // 端点地址
    PersistentKeepalive time.Duration     // 保活间隔
    AllowedIPs          []net.IPNet       // 允许的IP段
    Remove              bool              // 是否移除
    UpdateOnly          bool              // 是否仅更新
    ReplaceAllowedIPs   bool              // 是否替换允许的IP
}

// DeviceStats 设备统计信息
type DeviceStats struct {
    ReceiveBytes    uint64
    TransmitBytes   uint64
    LastHandshake   time.Time
    PeersCount      int
}

// PeerStats 对端节点统计信息
type PeerStats struct {
    PublicKey        PublicKey
    ReceiveBytes     uint64
    TransmitBytes    uint64
    LastHandshake    time.Time
    AllowedIPs       []net.IPNet
}

// Config 设备配置
type Config struct {
    PrivateKey      PrivateKey    // 私钥
    ListenPort      int           // 监听端口
    FirewallMark    int           // 防火墙标记
    ReplacePeers    bool          // 是否替换所有对端
    InterfaceName   string        // 接口名称
}

// NewDevice 创建WireGuard设备
func NewDevice(cfg Config) (Device, error)

// GenerateKeyPair 生成密钥对
func GenerateKeyPair() (PrivateKey, PublicKey, error)

// ParsePrivateKey 解析私钥
func ParsePrivateKey(s string) (PrivateKey, error)

// ParsePublicKey 解析公钥
func ParsePublicKey(s string) (PublicKey, error)
```

#### 6. 信令客户端 (signaling)

与信令服务器通信，协助节点建立P2P连接。

```go
package signaling

import (
    "context"
    "time"
)

// Client 信令客户端接口
type Client interface {
    // Connect 连接到信令服务器
    Connect(ctx context.Context) error
    
    // Disconnect 断开与信令服务器的连接
    Disconnect() error
    
    // IsConnected 返回是否已连接
    IsConnected() bool
    
    // Register 注册节点到信令服务器
    Register(nodeID string, publicKey []byte) error
    
    // RequestConnection 请求连接到指定节点
    RequestConnection(peerID string) (*ConnectionOffer, error)
    
    // RespondConnection 响应连接请求
    RespondConnection(offerID string, accept bool, candidates []ICECandidate) error
    
    // SendCandidates 发送ICE候选地址
    SendCandidates(peerID string, candidates []ICECandidate) error
    
    // GetPeerInfo 获取节点信息
    GetPeerInfo(peerID string) (*PeerInfo, error)
    
    // SetMessageHandler 设置消息处理器
    SetMessageHandler(handler MessageHandler)
    
    // SetErrorHandler 设置错误处理器
    SetErrorHandler(handler ErrorHandler)
}

// ConnectionOffer 连接请求
type ConnectionOffer struct {
    OfferID      string         // 请求ID
    PeerID       string         // 对端节点ID
    PeerPublicKey []byte        // 对端公钥
    Candidates   []ICECandidate  // ICE候选地址
    Timestamp    time.Time      // 时间戳
}

// ICECandidate ICE候选地址
type ICECandidate struct {
    Type      string // 候选类型
    Protocol  string // 协议
    Address   string // 地址
    Port      int    // 端口
    Priority  uint32 // 优先级
}

// PeerInfo 节点信息
type PeerInfo struct {
    ID         string    // 节点ID
    PublicKey  []byte    // 公钥
    VirtualIP  string    // 虚拟IP
    Status     string    // 状态
    LastSeen   time.Time // 最后在线时间
}

// MessageHandler 消息处理器
type MessageHandler func(msg Message)

// ErrorHandler 错误处理器
type ErrorHandler func(err error)

// Message 信令消息
type Message struct {
    Type    string          // 消息类型
    Payload json.RawMessage // 消息内容
    From    string          // 发送者
}

// Config 信令客户端配置
type Config struct {
    ServerURL       string        // 服务器地址
    NodeID          string        // 节点ID
    AuthToken       string        // 认证令牌
    ReconnectInterval time.Duration // 重连间隔
    RequestTimeout  time.Duration // 请求超时
}

// NewClient 创建信令客户端
func NewClient(cfg Config) Client
```

#### 7. 路由管理 (routing)

管理虚拟网络的路由表，实现数据包的正确转发。

```go
package routing

import (
    "net"
)

// Manager 路由管理器接口
type Manager interface {
    // AddRoute 添加路由
    AddRoute(route Route) error
    
    // RemoveRoute 移除路由
    RemoveRoute(dest net.IPNet) error
    
    // GetRoute 查询路由
    GetRoute(dest net.IP) (*Route, error)
    
    // GetAllRoutes 获取所有路由
    GetAllRoutes() []Route
    
    // UpdateRoute 更新路由
    UpdateRoute(route Route) error
    
    // Lookup 查找数据包路由
    Lookup(packet []byte) (*Route, error)
    
    // Start 启动路由管理器
    Start() error
    
    // Stop 停止路由管理器
    Stop() error
}

// Route 路由条目
type Route struct {
    Destination   net.IPNet    // 目标网络
    Gateway       net.IP       // 网关
    Device        string       // 出接口
    Metric        int          // 度量值
    PeerID        string       // 对端节点ID
    LastUpdated   time.Time    // 最后更新时间
    TTL           time.Duration // 生存时间
}

// RoutingTable 路由表
type RoutingTable struct {
    Routes []Route
}

// Config 路由管理配置
type Config struct {
    DefaultMetric     int           // 默认度量值
    RouteTimeout      time.Duration // 路由超时
    MaxRoutes         int           // 最大路由数
    EnableMulticast   bool          // 启用组播
}

// NewManager 创建路由管理器
func NewManager(cfg Config) Manager
```

### Services Layer - 服务层

#### 8. 端口转发服务 (portforward)

将本地端口代理到远程节点的指定端口。

```go
package portforward

import (
    "context"
    "net"
)

// Service 端口转发服务接口
type Service interface {
    // CreateForward 创建端口转发规则
    CreateForward(rule ForwardRule) error
    
    // RemoveForward 移除端口转发规则
    RemoveForward(ruleID string) error
    
    // GetForward 获取端口转发规则
    GetForward(ruleID string) (*ForwardRule, error)
    
    // GetAllForwards 获取所有端口转发规则
    GetAllForwards() []ForwardRule
    
    // StartForward 启动端口转发
    StartForward(ruleID string) error
    
    // StopForward 停止端口转发
    StopForward(ruleID string) error
    
    // GetStats 获取端口转发统计
    GetStats(ruleID string) (ForwardStats, error)
    
    // Start 启动服务
    Start() error
    
    // Stop 停止服务
    Stop() error
}

// ForwardRule 端口转发规则
type ForwardRule struct {
    ID          string      // 规则ID
    Name        string      // 规则名称
    LocalAddr   string      // 本地监听地址
    LocalPort   int         // 本地端口
    RemotePeer  string      // 远程节点ID
    RemotePort  int         // 远程端口
    Protocol    string      // 协议(tcp/udp)
    Enabled     bool        // 是否启用
    CreatedAt   time.Time   // 创建时间
}

// ForwardStats 端口转发统计
type ForwardStats struct {
    RuleID          string
    ConnectionsActive   int64
    ConnectionsTotal    int64
    BytesSent           uint64
    BytesReceived       uint64
    LastActivity        time.Time
}

// Config 端口转发配置
type Config struct {
    MaxForwards     int           // 最大转发规则数
    BufferSize      int           // 缓冲区大小
    IdleTimeout     time.Duration // 空闲超时
}

// NewService 创建端口转发服务
func NewService(cfg Config) Service
```

#### 9. 节点发现服务 (discovery)

发现和跟踪网络中的其他节点。

```go
package discovery

import (
    "context"
    "time"
)

// Service 节点发现服务接口
type Service interface {
    // Start 启动发现服务
    Start() error
    
    // Stop 停止发现服务
    Stop() error
    
    // Register 注册节点
    Register(node NodeInfo) error
    
    // Unregister 注销节点
    Unregister(nodeID string) error
    
    // Discover 发现节点
    Discover() ([]NodeInfo, error)
    
    // GetNode 获取节点信息
    GetNode(nodeID string) (*NodeInfo, error)
    
    // GetAllNodes 获取所有节点
    GetAllNodes() []NodeInfo
    
    // SetNodeStatus 设置节点状态
    SetNodeStatus(nodeID string, status NodeStatus) error
    
    // SetHandler 设置节点变更处理器
    SetHandler(handler NodeHandler)
}

// NodeInfo 节点信息
type NodeInfo struct {
    ID           string            // 节点ID
    PublicKey    []byte            // 公钥
    VirtualIP    string            // 虚拟IP
    Addresses    []string          // 地址列表
    Status       NodeStatus        // 状态
    Metadata     map[string]string // 元数据
    LastSeen     time.Time         // 最后在线时间
    JoinedAt     time.Time         // 加入时间
}

// NodeStatus 节点状态
type NodeStatus int

const (
    NodeStatusUnknown    NodeStatus = 0
    NodeStatusOnline     NodeStatus = 1
    NodeStatusOffline    NodeStatus = 2
    NodeStatusConnecting NodeStatus = 3
    NodeStatusError      NodeStatus = 4
)

// NodeHandler 节点变更处理器
type NodeHandler func(event NodeEvent)

// NodeEvent 节点事件
type NodeEvent struct {
    Type     EventType  // 事件类型
    NodeID   string     // 节点ID
    OldState NodeStatus // 旧状态
    NewState NodeStatus // 新状态
    Timestamp time.Time // 时间戳
}

// EventType 事件类型
type EventType int

const (
    EventNodeJoined   EventType = 0
    EventNodeLeft     EventType = 1
    EventNodeUpdated  EventType = 2
)

// Config 发现服务配置
type Config struct {
    DiscoveryInterval   time.Duration // 发现间隔
    NodeTimeout         time.Duration // 节点超时
    MaxNodes            int           // 最大节点数
    EnableDHT           bool          // 启用DHT
    DHTBootstrapNodes   []string      // DHT引导节点
}

// NewService 创建发现服务
func NewService(cfg Config) Service
```

#### 10. 配置管理 (config)

管理系统配置参数。

```go
package config

import (
    "time"
)

// Manager 配置管理器接口
type Manager interface {
    // Load 从文件加载配置
    Load(path string) error
    
    // Save 保存配置到文件
    Save(path string) error
    
    // Get 获取配置值
    Get(key string) interface{}
    
    // GetString 获取字符串配置
    GetString(key string) string
    
    // GetInt 获取整数配置
    GetInt(key string) int
    
    // GetBool 获取布尔配置
    GetBool(key string) bool
    
    // GetDuration 获取时间间隔配置
    GetDuration(key string) time.Duration
    
    // Set 设置配置值
    Set(key string, value interface{}) error
    
    // SetDefault 设置默认值
    SetDefault(key string, value interface{})
    
    // Watch 监视配置变更
    Watch(key string, handler ChangeHandler)
    
    // Reload 热重载配置
    Reload() error
    
    // Validate 验证配置有效性
    Validate() error
}

// ChangeHandler 配置变更处理器
type ChangeHandler func(key string, oldVal interface{}, newVal interface{})

// Config 系统配置
type Config struct {
    Node      NodeConfig      `yaml:"node" json:"node"`
    Network   NetworkConfig   `yaml:"network" json:"network"`
    Security  SecurityConfig  `yaml:"security" json:"security"`
    Discovery DiscoveryConfig `yaml:"discovery" json:"discovery"`
    API       APIConfig       `yaml:"api" json:"api"`
    Logging   LoggingConfig   `yaml:"logging" json:"logging"`
}

// NodeConfig 节点配置
type NodeConfig struct {
    ID              string   `yaml:"id" json:"id"`
    Name            string   `yaml:"name" json:"name"`
    VirtualIP       string   `yaml:"virtual_ip" json:"virtual_ip"`
    ListenPort      int      `yaml:"listen_port" json:"listen_port"`
    DataDir         string   `yaml:"data_dir" json:"data_dir"`
}

// NetworkConfig 网络配置
type NetworkConfig struct {
    InterfaceName   string   `yaml:"interface_name" json:"interface_name"`
    MTU             int      `yaml:"mtu" json:"mtu"`
    Subnet          string   `yaml:"subnet" json:"subnet"`
    DNS             []string `yaml:"dns" json:"dns"`
}

// SecurityConfig 安全配置
type SecurityConfig struct {
    PrivateKeyPath  string   `yaml:"private_key_path" json:"private_key_path"`
    PresharedKey    string   `yaml:"preshared_key" json:"preshared_key"`
    AllowedPeers    []string `yaml:"allowed_peers" json:"allowed_peers"`
}

// DiscoveryConfig 发现配置
type DiscoveryConfig struct {
    SignalingServer string   `yaml:"signaling_server" json:"signaling_server"`
    STUNServers     []string `yaml:"stun_servers" json:"stun_servers"`
    TURNServers     []string `yaml:"turn_servers" json:"turn_servers"`
}

// APIConfig API配置
type APIConfig struct {
    Enabled         bool     `yaml:"enabled" json:"enabled"`
    ListenAddr      string   `yaml:"listen_addr" json:"listen_addr"`
    AuthToken       string   `yaml:"auth_token" json:"auth_token"`
}

// LoggingConfig 日志配置
type LoggingConfig struct {
    Level           string `yaml:"level" json:"level"`
    Format          string `yaml:"format" json:"format"`
    Output          string `yaml:"output" json:"output"`
    MaxSize         int    `yaml:"max_size" json:"max_size"`
    MaxBackups      int    `yaml:"max_backups" json:"max_backups"`
    MaxAge          int    `yaml:"max_age" json:"max_age"`
}

// NewManager 创建配置管理器
func NewManager() Manager

// LoadConfig 从文件加载配置
func LoadConfig(path string) (*Config, error)

// DefaultConfig 返回默认配置
func DefaultConfig() *Config
```

#### 11. 虚拟DNS服务 (dns)

提供虚拟网络内的域名解析服务。

```go
package dns

import (
    "net"
    "time"
)

// Server DNS服务器接口
type Server interface {
    // Start 启动DNS服务器
    Start() error
    
    // Stop 停止DNS服务器
    Stop() error
    
    // AddRecord 添加DNS记录
    AddRecord(record DNSRecord) error
    
    // RemoveRecord 移除DNS记录
    RemoveRecord(name string) error
    
    // GetRecord 获取DNS记录
    GetRecord(name string) (*DNSRecord, error)
    
    // Resolve 解析域名
    Resolve(name string) ([]net.IP, error)
    
    // SetUpstream 设置上游DNS
    SetUpstream(servers []string) error
    
    // GetStats 获取统计信息
    GetStats() DNSStats
}

// DNSRecord DNS记录
type DNSRecord struct {
    Name       string    // 域名
    Type       string    // 记录类型(A/AAAA/TXT等)
    Value      string    // 记录值
    TTL        int       // TTL(秒)
    Priority   int       // 优先级(用于MX/SRV)
    CreatedAt  time.Time // 创建时间
}

// DNSStats DNS统计信息
type DNSStats struct {
    QueriesTotal       uint64
    QueriesSuccess     uint64
    QueriesFailed      uint64
    CacheHits          uint64
    CacheMisses        uint64
    AverageLatencyMs   float64
}

// Config DNS配置
type Config struct {
    ListenAddr      string        // 监听地址
    Port            int           // 监听端口
    UpstreamServers []string      // 上游DNS服务器
    CacheSize       int           // 缓存大小
    CacheTTL        time.Duration // 缓存TTL
    EnableLogging   bool          // 启用日志
}

// NewServer 创建DNS服务器
func NewServer(cfg Config) Server
```

#### 12. 访问控制 (acl)

控制节点间的访问权限。

```go
package acl

import (
    "net"
)

// Manager 访问控制管理器接口
type Manager interface {
    // LoadPolicy 加载访问控制策略
    LoadPolicy(policy Policy) error
    
    // AddRule 添加访问规则
    AddRule(rule Rule) error
    
    // RemoveRule 移除访问规则
    RemoveRule(ruleID string) error
    
    // GetRule 获取访问规则
    GetRule(ruleID string) (*Rule, error)
    
    // GetAllRules 获取所有访问规则
    GetAllRules() []Rule
    
    // CheckAccess 检查访问权限
    CheckAccess(srcPeerID string, dstPeerID string, action Action) (bool, error)
    
    // CheckPacket 检查数据包权限
    CheckPacket(src net.IP, dst net.IP, protocol string, port int) (bool, error)
    
    // Reload 重载策略
    Reload() error
}

// Rule 访问规则
type Rule struct {
    ID          string        // 规则ID
    Name        string        // 规则名称
    Source      string        // 源(节点ID/CIDR/any)
    Destination string        // 目标(节点ID/CIDR/any)
    Protocol    string        // 协议(tcp/udp/icmp/any)
    Ports       []int         // 端口列表
    Action      Action        // 动作(Allow/Deny)
    Priority    int           // 优先级
    Enabled     bool          // 是否启用
}

// Action 访问动作
type Action int

const (
    ActionAllow Action = 0
    ActionDeny  Action = 1
)

// Policy 访问控制策略
type Policy struct {
    DefaultAction Action // 默认动作
    Rules         []Rule // 规则列表
}

// Config ACL配置
type Config struct {
    PolicyFile      string        // 策略文件路径
    AutoReload      bool          // 自动重载
    ReloadInterval  time.Duration // 重载间隔
}

// NewManager 创建ACL管理器
func NewManager(cfg Config) Manager
```

#### 13. 连接池管理 (connpool)

管理P2P连接池。

```go
package connpool

import (
    "context"
    "time"
)

// Pool 连接池接口
type Pool interface {
    // Get 从连接池获取连接
    Get(ctx context.Context, peerID string) (Connection, error)
    
    // Put 将连接放回连接池
    Put(conn Connection) error
    
    // Remove 从连接池移除连接
    Remove(peerID string) error
    
    // Close 关闭连接池
    Close() error
    
    // Stats 返回连接池统计
    Stats() PoolStats
}

// Connection 连接池连接接口
type Connection interface {
    // PeerID 返回对端节点ID
    PeerID() string
    
    // IsActive 返回连接是否活跃
    IsActive() bool
    
    // LastUsed 返回最后使用时间
    LastUsed() time.Time
    
    // Close 关闭连接
    Close() error
}

// PoolStats 连接池统计
type PoolStats struct {
    TotalConnections    int
    ActiveConnections   int
    IdleConnections     int
    WaitCount           int64
    WaitDuration        time.Duration
}

// Config 连接池配置
type Config struct {
    MaxSize         int           // 最大连接数
    MinIdle         int           // 最小空闲连接
    MaxIdleTime     time.Duration // 最大空闲时间
    MaxLifetime     time.Duration // 最大生命周期
    AcquireTimeout  time.Duration // 获取连接超时
}

// NewPool 创建连接池
func NewPool(cfg Config) Pool
```

### Management Layer - 管理层

#### 14. CLI工具 (cli)

命令行管理工具。

```go
package cli

import (
    "context"
)

// CLI 命令行接口
type CLI interface {
    // Run 运行CLI
    Run(ctx context.Context, args []string) error
    
    // AddCommand 添加命令
    AddCommand(cmd Command) error
    
    // SetDefaultCommand 设置默认命令
    SetDefaultCommand(name string) error
}

// Command CLI命令接口
type Command interface {
    // Name 返回命令名称
    Name() string
    
    // Usage 返回命令用法
    Usage() string
    
    // Description 返回命令描述
    Description() string
    
    // Execute 执行命令
    Execute(args []string) error
}

// Commands

// StatusCommand 状态命令
type StatusCommand struct {
    GetNodeStatus func() (NodeStatus, error)
    GetPeers      func() ([]PeerInfo, error)
}

// PeersCommand 节点命令
type PeersCommand struct {
    List   func() ([]PeerInfo, error)
    Add    func(peerID string, virtualIP string) error
    Remove func(peerID string) error
}

// ForwardCommand 端口转发命令
type ForwardCommand struct {
    List   func() ([]ForwardRule, error)
    Add    func(rule ForwardRule) error
    Remove func(ruleID string) error
    Start  func(ruleID string) error
    Stop   func(ruleID string) error
}

// ConfigCommand 配置命令
type ConfigCommand struct {
    Get    func(key string) (string, error)
    Set    func(key string, value string) error
    Reload func() error
}

// LogsCommand 日志命令
type LogsCommand struct {
    Follow func(follow bool, lines int) error
}

// NewCLI 创建CLI
func NewCLI() CLI
```

#### 15. REST API服务 (api)

RESTful API服务。

```go
package api

import (
    "context"
    "net/http"
)

// Server API服务器接口
type Server interface {
    // Start 启动API服务器
    Start() error
    
    // Stop 停止API服务器
    Stop(ctx context.Context) error
    
    // AddRoute 添加路由
    AddRoute(path string, handler http.Handler) error
    
    // UseMiddleware 使用中间件
    UseMiddleware(middleware Middleware)
    
    // SetAuthHandler 设置认证处理器
    SetAuthHandler(handler AuthHandler)
}

// Middleware HTTP中间件
type Middleware func(next http.Handler) http.Handler

// AuthHandler 认证处理器
type AuthHandler func(r *http.Request) (bool, error)

// Handlers API处理器

type NodeHandler struct {
    GetStatus   func() (*NodeStatus, error)
    GetPeers    func() ([]PeerInfo, error)
    GetPeer     func(peerID string) (*PeerInfo, error)
    ConnectPeer func(peerID string) error
}

type NetworkHandler struct {
    GetInterfaces func() ([]InterfaceInfo, error)
    GetRoutes     func() ([]RouteInfo, error)
    GetStats      func() (*NetworkStats, error)
}

type ForwardHandler struct {
    ListForwards   func() ([]ForwardRule, error)
    CreateForward  func(rule ForwardRule) error
    DeleteForward  func(ruleID string) error
    GetForward     func(ruleID string) (*ForwardRule, error)
}

type ConfigHandler struct {
    GetConfig   func() (*ConfigResponse, error)
    UpdateConfig func(cfg ConfigUpdate) error
}

type LogsHandler struct {
    GetLogs     func(query LogQuery) (*LogResponse, error)
    StreamLogs  func() (chan LogEntry, error)
}

// Config API配置
type Config struct {
    ListenAddr      string        // 监听地址
    Port            int           // 监听端口
    AuthToken       string        // 认证令牌
    EnableCORS      bool          // 启用CORS
    MaxRequestSize  int64         // 最大请求体大小
    ReadTimeout     time.Duration // 读取超时
    WriteTimeout    time.Duration // 写入超时
}

// NewServer 创建API服务器
func NewServer(cfg Config) Server
```

#### 16. 监控与日志 (monitoring)

监控和日志服务。

```go
package monitoring

import (
    "context"
    "time"
)

// Monitor 监控接口
type Monitor interface {
    // Start 启动监控
    Start() error
    
    // Stop 停止监控
    Stop() error
    
    // RecordMetric 记录指标
    RecordMetric(name string, value float64, labels map[string]string)
    
    // GetMetrics 获取指标
    GetMetrics() ([]Metric, error)
    
    // SetAlertHandler 设置告警处理器
    SetAlertHandler(handler AlertHandler)
    
    // ExportPrometheus 导出Prometheus格式指标
    ExportPrometheus() string
}

// Logger 日志接口
type Logger interface {
    // Debug 输出调试日志
    Debug(msg string, fields ...Field)
    
    // Info 输出信息日志
    Info(msg string, fields ...Field)
    
    // Warn 输出警告日志
    Warn(msg string, fields ...Field)
    
    // Error 输出错误日志
    Error(msg string, fields ...Field)
    
    // Fatal 输出致命错误日志
    Fatal(msg string, fields ...Field)
    
    // WithField 添加上下文字段
    WithField(key string, value interface{}) Logger
    
    // WithFields 添加上下文字段
    WithFields(fields Fields) Logger
}

// Field 日志字段
type Field struct {
    Key   string
    Value interface{}
}

// Fields 日志字段集合
type Fields map[string]interface{}

// Metric 指标
type Metric struct {
    Name      string
    Value     float64
    Labels    map[string]string
    Timestamp time.Time
}

// AlertHandler 告警处理器
type AlertHandler func(alert Alert)

// Alert 告警
type Alert struct {
    ID        string
    Severity  AlertSeverity
    Message   string
    Metric    string
    Value     float64
    Threshold float64
    Timestamp time.Time
}

// AlertSeverity 告警级别
type AlertSeverity int

const (
    AlertSeverityInfo     AlertSeverity = 0
    AlertSeverityWarning  AlertSeverity = 1
    AlertSeverityCritical AlertSeverity = 2
)

// LogEntry 日志条目
type LogEntry struct {
    Timestamp time.Time
    Level     string
    Message   string
    Fields    Fields
}

// Config 监控配置
type MonitorConfig struct {
    Interval        time.Duration
    Retention       time.Duration
    EnableAlerts    bool
}

// LogConfig 日志配置
type LogConfig struct {
    Level          string
    Output         string
    MaxSize        int
    MaxBackups     int
    MaxAge         int
    Compress       bool
}

// NewMonitor 创建监控器
func NewMonitor(cfg MonitorConfig) Monitor

// NewLogger 创建日志器
func NewLogger(cfg LogConfig) Logger
```

## Data Models

### 核心数据结构

```mermaid
classDiagram
    class Node {
        +string ID
        +string Name
        +string VirtualIP
        +[]string Addresses
        +PublicKey PublicKey
        +NodeStatus Status
        +time.Time LastSeen
        +time.Time JoinedAt
        +map~string,string~ Metadata
    }

    class Peer {
        +string ID
        +string VirtualIP
        +PublicKey PublicKey
        +[]Candidate Candidates
        +ConnectionState State
        +time.Time LastHandshake
        +uint64 BytesSent
        +uint64 BytesReceived
    }

    class Connection {
        +string ID
        +string PeerID
        +net.Addr LocalAddr
        +net.Addr RemoteAddr
        +bool IsConnected
        +time.Time EstablishedAt
        +time.Duration Latency
    }

    class Route {
        +net.IPNet Destination
        +string Gateway
        +string Device
        +int Metric
        +string PeerID
        +time.Time LastUpdated
    }

    class ForwardRule {
        +string ID
        +string Name
        +string LocalAddr
        +int LocalPort
        +string RemotePeer
        +int RemotePort
        +string Protocol
        +bool Enabled
    }

    class ACLRule {
        +string ID
        +string Source
        +string Destination
        +string Protocol
        +[]int Ports
        +Action Action
        +int Priority
    }

    class Config {
        +NodeConfig Node
        +NetworkConfig Network
        +SecurityConfig Security
        +DiscoveryConfig Discovery
    }

    Node --> Peer : connects to
    Peer --> Connection : has
    Peer --> Route : routed by
    Node --> ForwardRule : configures
    Node --> ACLRule : enforces
    Node --> Config : uses
```

### 数据持久化

| 数据类型 | 存储方式 | 持久化策略 |
|---------|---------|-----------|
| 节点配置 | JSON/YAML文件 | 每次变更即时写入 |
| 节点状态 | 内存 | 运行时动态，不持久化 |
| 路由表 | 内存+可选快照 | 定期快照到文件 |
| 连接历史 | 可选日志文件 | 异步批量写入 |
| ACL规则 | JSON/YAML文件 | 每次变更即时写入 |
| 端口转发规则 | JSON/YAML文件 | 每次变更即时写入 |
| 监控指标 | 内存环形缓冲区 | 定期归档或丢弃 |

## Correctness Properties

### 系统不变式

1. **唯一节点ID**: 网络中每个节点必须有唯一的ID，不允许重复
2. **虚拟IP唯一性**: 每个虚拟IP只能分配给一个节点
3. **路由一致性**: 路由表必须与网络拓扑保持一致，避免路由循环
4. **连接状态一致性**: P2P连接状态必须与ICE和QUIC层状态保持一致
5. **密钥安全**: 私钥永不离开节点，公钥可安全分发
6. **访问控制**: 未经授权的连接请求必须被拒绝

### 边界条件

| 边界条件 | 约束 | 处理策略 |
|---------|------|---------|
| 最大节点数 | 100 | 拒绝新节点加入，记录告警 |
| 最大连接数 | 50/节点 | 按优先级释放旧连接或拒绝新连接 |
| 最大路由数 | 500 | 触发路由表清理，优先保留活跃路由 |
| 最大端口转发规则 | 20 | 拒绝创建新规则，返回明确错误 |
| MTU限制 | 1280-65535 | 自动协商或配置检查 |
| 密钥轮换周期 | 24小时-30天 | 可配置，默认7天 |
| 连接保活间隔 | 10-300秒 | 可配置，默认25秒 |

## Error Handling

### 错误分类与处理策略

```mermaid
flowchart TD
    A[错误发生] --> B{错误类型}
    B -->|网络错误| C[重试+指数退避]
    B -->|配置错误| D[立即返回错误+提示]
    B -->|资源不足| E[释放资源+优雅降级]
    B -->|安全错误| F[记录安全事件+拒绝]
    B -->|内部错误| G[记录日志+恢复]

    C --> H{重试次数}
    H -->|未超限| I[等待后继续]
    H -->|已超限| J[返回错误+降级]

    I --> C
    J --> K[通知上层]
    D --> K
    E --> K
    F --> K
    G --> K

    K --> L[恢复/终止]
```

### 错误码定义

| 错误码 | 名称 | 描述 | 处理建议 |
|-------|------|------|---------|
| E0001 | ErrTUNCreateFailed | TUN设备创建失败 | 检查权限，尝试sudo或CAP_NET_ADMIN |
| E0002 | ErrWireGuardInitFailed | WireGuard初始化失败 | 检查密钥配置，验证系统支持 |
| E0003 | ErrICEFailed | ICE连接建立失败 | 检查STUN/TURN服务器配置，尝试中继模式 |
| E0004 | ErrPeerNotFound | 对端节点未找到 | 检查节点ID，通过信令服务器发现 |
| E0005 | ErrAuthFailed | 认证失败 | 检查密钥，验证节点权限 |
| E0006 | ErrRouteConflict | 路由冲突 | 检查网络配置，解决地址冲突 |
| E0007 | ErrMaxConnections | 连接数达到上限 | 释放不活跃连接或增加限制 |
| E0008 | ErrNATTraversalFailed | NAT穿透失败 | 使用TURN中继或检查防火墙配置 |
| E0009 | ErrConfigInvalid | 配置无效 | 验证配置文件格式和内容 |
| E0010 | ErrPortForwardFailed | 端口转发失败 | 检查端口占用和目标节点可达性 |

### 恢复机制

1. **自动重试**: 网络错误默认重试3次，采用指数退避策略(1s, 2s, 4s)
2. **优雅降级**: 连接失败时尝试使用TURN中继
3. **状态同步**: 连接异常断开后自动清理资源并通知相关模块
4. **配置热重载**: 配置错误不中断服务，记录错误等待修正
5. **断路器模式**: 连续失败的连接暂时隔离，避免级联故障

### 日志记录规范

| 日志级别 | 使用场景 | 输出内容 |
|---------|---------|---------|
| DEBUG | 开发调试，详细流程追踪 | 函数调用参数，内部状态变化 |
| INFO | 正常运行事件 | 节点加入/离开，连接建立/断开，配置变更 |
| WARN | 需要注意但不影响运行的事件 | 重试发生，性能下降，非致命错误 |
| ERROR | 影响功能但可恢复的错误 | 连接失败，资源不足，配置错误 |
| FATAL | 不可恢复的严重错误 | 致命异常，启动失败，立即终止 |

## Test Strategy

### 测试层级

```mermaid
graph TD
    A[测试策略] --> B[单元测试]
    A --> C[集成测试]
    A --> D[端到端测试]
    A --> E[性能测试]
    A --> F[安全测试]

    B --> B1[模块接口测试]
    B --> B2[边界条件测试]
    B --> B3[错误处理测试]

    C --> C1[模块间交互测试]
    C --> C2[协议实现测试]
    C --> C3[配置加载测试]

    D --> D1[多节点组网测试]
    D --> D2[NAT穿透场景测试]
    D --> D3[故障恢复测试]

    E --> E1[连接建立性能]
    E --> E2[吞吐量测试]
    E --> E3[延迟测试]
    E --> E4[资源占用测试]

    F --> F1[加密算法测试]
    F --> F2[密钥管理测试]
    F --> F3[访问控制测试]
```

### 单元测试

| 模块 | 测试覆盖率目标 | 关键测试场景 |
|------|--------------|-------------|
| tun | 85% | 设备创建/关闭，数据包读写，MTU变更 |
| p2p | 90% | 连接建立/断开，连接池管理，并发连接 |
| ice | 85% | 候选收集，连通性检测，状态机转换 |
| quic | 80% | 流管理，多路复用，连接迁移 |
| wireguard | 90% | 密钥生成，加密/解密，握手协议 |
| signaling | 85% | 消息收发，重连逻辑，错误处理 |
| routing | 85% | 路由表CRUD，最长前缀匹配，路由环路检测 |
| portforward | 80% | 规则管理，流量转发，统计计数 |
| discovery | 80% | 节点发现，状态同步，超时处理 |
| config | 90% | 配置加载，验证，热重载 |
| dns | 80% | 域名解析，缓存，递归查询 |
| acl | 85% | 规则匹配，权限检查，策略更新 |

### 集成测试

#### 测试场景

1. **组网测试**: 验证多节点能够成功建立虚拟网络
2. **NAT穿透测试**: 模拟不同类型NAT环境，验证穿透成功率
3. **密钥轮换测试**: 验证密钥自动轮换不影响现有连接
4. **配置热重载测试**: 验证配置变更即时生效
5. **故障转移测试**: 模拟节点故障，验证网络自愈能力

#### 测试环境

```yaml
# docker-compose.yml 示例
test-network:
  nodes:
    - node1: # 公网节点
        network: public
    - node2: # NAT后节点(全锥型)
        network: nat-fullcone
    - node3: # NAT后节点(限制型)
        network: nat-restricted
    - node4: # NAT后节点(对称型)
        network: nat-symmetric
  services:
    - stun-server
    - turn-server
    - signaling-server
```

### 端到端测试

| 测试用例 | 前置条件 | 操作步骤 | 预期结果 |
|---------|---------|---------|---------|
| TC001 基本组网 | 启动3个节点 | 节点互相发现并建立连接 | 任意节点可ping通其他节点虚拟IP |
| TC002 端口转发 | 节点A运行Web服务 | 节点B配置端口转发到节点A | 节点B可访问节点A的Web服务 |
| TC003 NAT穿透 | 节点在NAT后 | 启动节点并尝试P2P连接 | 成功建立直接连接或TURN中继 |
| TC004 节点下线 | 节点A与B已连接 | 节点A离线 | 节点B检测到断开并清理资源 |
| TC005 密钥轮换 | 节点已建立连接 | 触发密钥轮换 | 连接保持，新密钥生效 |
| TC006 并发连接 | 10个节点同时加入 | 同时建立连接 | 所有节点成功组网 |
| TC007 长时间运行 | 节点运行7天 | 持续监控 | 无内存泄漏，性能稳定 |
| TC008 配置变更 | 节点运行中 | 热重载配置 | 配置变更生效，连接不受影响 |

### 性能测试

#### 测试指标

| 指标 | 目标值 | 测试方法 |
|------|-------|---------|
| 连接建立时间 | < 5s | 测量ICE握手到QUIC握手完成时间 |
| 吞吐率 | > 500Mbps | iperf3测试节点间带宽 |
| 延迟 | < 10ms(同区域) | ping测试虚拟IP延迟 |
| CPU占用 | < 20%(1Gbps) | 压力测试监控CPU使用率 |
| 内存占用 | < 100MB | 长期运行监控内存曲线 |
| 并发连接 | 50/节点 | 逐步增加连接数直到失败 |
| 节点发现时间 | < 30s | 测量新节点被发现时间 |
| 故障检测时间 | < 60s | 模拟节点故障检测耗时 |

#### 性能测试工具

```bash
# 带宽测试
iperf3 -c $VIRTUAL_IP

# 延迟测试
ping -c 100 $VIRTUAL_IP

# 并发连接测试
./stress-test --connections 50 --duration 10m

# 内存分析
go test -memprofile mem.prof ./...
go tool pprof -top mem.prof
```

### 安全测试

| 测试项 | 测试内容 | 验证目标 |
|--------|---------|---------|
| 密钥生成 | 验证密钥随机性 | 密钥不可预测 |
| 加密强度 | 验证WireGuard加密 | 数据包不可破解 |
| 中间人攻击 | 模拟MITM | 连接被拒绝 |
| 重放攻击 | 重发历史数据包 | 数据包被丢弃 |
| 认证绕过 | 尝试无认证连接 | 连接被拒绝 |
| 访问控制 | 越权访问测试 | 访问被拒绝 |
| DoS防护 | 洪水攻击测试 | 系统保持稳定 |
| 密钥泄露 | 模拟密钥泄露场景 | 快速轮换密钥 |

## References

[^1]: WireGuard Protocol - [WireGuard: Next Generation Kernel Network Tunnel](https://www.wireguard.com/)
[^2]: QUIC Protocol - [RFC 9000: QUIC: A UDP-Based Multiplexed and Secure Transport](https://datatracker.ietf.org/doc/html/rfc9000)
[^3]: ICE Framework - [RFC 8445: Interactive Connectivity Establishment (ICE)](https://datatracker.ietf.org/doc/html/rfc8445)
[^4]: TUN/TAP - [Universal TUN/TAP device driver](https://www.kernel.org/doc/Documentation/networking/tuntap.txt)
[^5]: Go网络编程 - [Go net package](https://pkg.go.dev/net)
[^6]: P2P网络架构 - [Peer-to-Peer Systems and Applications](https://link.springer.com/book/10.1007/b136585)
[^7]: libp2p - [libp2p: A modular network stack](https://libp2p.io/)
