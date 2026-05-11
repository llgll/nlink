# NLink 客户端架构设计文档（V1.0）

**文档类型**：客户端整体架构设计  
**项目名称**：NLink 去中心化P2P虚拟内网组网系统  
**运行环境**：Windows / Linux / Android  
**开发语言**：Golang 1.21+  
**架构模式**：跨平台统一内核 + 平台适配层 + TUN虚拟网卡

---

## 一、整体架构总览

### 1.1 架构全景图

```
┌───────────────────────────────────────────────────────────────────────────────────┐
│                           NLink Client Architecture                               │
├───────────────────────────────────────────────────────────────────────────────────┤
│                                                                                   │
│  ┌──────────────────────────────────────────────────────────────────────────┐    │
│  │                     平台适配层 (Platform Layer)                         │    │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  ┌────────────┐ │    │
│  │  │   Windows    │  │    Linux     │  │   Android    │  │  Web/H5    │ │    │
│  │  │   CLI工具    │  │   CLI工具    │  │  VpnService  │  │  管理后台   │ │    │
│  │  │  Windows服务 │  │  systemd服务 │  │  移动端UI    │  │  Tailwind 4│ │    │
│  │  │  Wintun驱动  │  │  /dev/net/tun│  │  省电策略适配│  │  纯HTTP交互│ │    │
│  │  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘  └─────┬──────┘ │    │
│  │         │                 │                 │                │         │    │
│  │         └─────────────────┼─────────────────┘                │         │    │
│  │                           │                                  │         │    │
│  │                           ▼                                  │         │    │
│  │  ┌────────────────────────────────────────┐   ┌─────────────┴───────┐ │    │
│  │  │     平台抽象接口 (Platform Interface)  │   │   HTTP API 层       │ │    │
│  │  │  - 虚拟网卡管理接口                    │   │  - Axios 封装       │ │    │
│  │  │  - 系统路由配置接口                    │   │  - Token 注入       │ │    │
│  │  │  - 后台服务托管接口                    │   │  - IndexedDB 存储   │ │    │
│  │  │  - 存储路径管理接口                    │   │                     │ │    │
│  │  └────────────────────────────────────────┘   └─────────────────────┘ │    │
│  └──────────────────────────────────────────────────────────────────────────┘    │
│                                    │                                        │
│                                    ▼                                        │
│  ┌─────────────────────────────────────────────────────────────────────┐   │
│  │                    核心内核层 (Core Kernel)                         │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌──────────────────────────┐   │   │
│  │  │ 连接管理    │  │ NAT探测     │  │ P2P引擎                  │   │   │
│  │  │ Connection  │  │ Detector    │  │ - UDP打洞                │   │   │
│  │  │ - WS信令    │  │ - STUN协议  │  │ - TCP打洞                │   │   │
│  │  │ - 心跳保活  │  │ - 类型判定  │  │ - 连接协商               │   │   │
│  │  │ - 断线重连  │  │             │  │ - 静默重试               │   │   │
│  │  └─────────────┘  └─────────────┘  └──────────────────────────┘   │   │
│  │                                                                     │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌──────────────────────────┐   │   │
│  │  │ 虚拟网卡    │  │ 流量调度    │  │ 加密模块                 │   │   │
│  │  │ TUN Manager │  │ Scheduler   │  │ - ChaCha20-Poly1305      │   │   │
│  │  │ - 包收发    │  │ - 局域网优先│  │ - 密钥协商               │   │   │
│  │  │ - MTU管理   │  │ - P2P直连   │  │ - 会话密钥               │   │   │
│  │  │ - 路由注入  │  │ - 中转降级  │  │                          │   │   │
│  │  └─────────────┘  └─────────────┘  └──────────────────────────┘   │   │
│  │                                                                     │   │
│  │  ┌─────────────┐  ┌─────────────┐                                  │   │
│  │  │ 设备管理    │  │ 配置管理    │                                  │   │   │
│  │  │ DeviceMgr   │  │ ConfigMgr   │                                  │   │   │
│  │  │ - 设备注册  │  │ - 本地配置  │                                  │   │   │
│  │  │ - IP申请    │  │ - 服务端配置│                                  │   │   │
│  │  │ - 状态同步  │  │ - 网络配置  │                                  │   │   │
│  │  └─────────────┘  └─────────────┘                                  │   │   │
│  └─────────────────────────────────────────────────────────────────────┘   │
│                                    │                                        │
│                                    ▼                                        │
│  ┌──────────────────────────────────────────────────────────────────────────┐    │
│  │                     数据存储层 (Storage Layer)                          │    │
│  │  ┌─────────────────────────┐  ┌────────────────────────┐  ┌──────────┐ │    │
│  │  │     BadgerDB            │  │       内存缓存          │  │ IndexedDB│ │    │
│  │  │  (Windows/Linux/        │  │  - 在线设备列表         │  │ (Web/H5) │ │    │
│  │  │   Android原生客户端)    │  │  - P2P连接状态          │  │ - Token  │ │    │
│  │  │  - 设备密钥             │  │  - NAT类型缓存          │  │ - 设备   │ │    │
│  │  │  - 本地配置             │  │  - 会话密钥             │  │   列表   │ │    │
│  │  │  - 虚拟IP配置           │  │  - 路由表缓存           │  │ - 配置   │ │    │
│  │  │  - 历史日志             │  │                         │  │          │ │    │
│  │  │  加密存储 │ 本地嵌入式  │  │  临时 │ 程序退出即清理 │  │ Dexie.js │ │    │
│  │  └─────────────────────────┘  └────────────────────────┘  └──────────┘ │    │
│  └──────────────────────────────────────────────────────────────────────────┘    │
│                                                                             │
└─────────────────────────────────────────────────────────────────────────────┘
```

### 1.2 架构设计原则

| 原则 | 说明 | 落地方式 |
|------|------|----------|
| **跨平台统一** | 三端共用同一Go内核 | 平台适配层隔离差异，核心业务无差异 |
| **低资源占用** | 适配低配设备 | 内存占用≤100MB，CPU低负载 |
| **后台常驻** | 7×24小时稳定运行 | 系统服务托管，崩溃自启 |
| **无感切换** | 网络切换不中断 | 智能重连，状态保持 |
| **安全优先** | 本地数据加密存储 | BadgerDB加密，无明文配置 |

---

## 二、项目目录结构

```
nlink-client/                                    # 各平台客户端仓库
├── cmd/
│   └── main.go                                  # 平台入口
├── go.mod                                       # 引入 nlink-core 公共模块
└── ...                                          # 平台专属代码

nlink-core/                                      # 公共核心模块（独立仓库/Go Module）
├── go.mod                                       # 模块定义: github.com/nlink/core
│
├── kernel/                                      # 核心内核包
│   ├── kernel.go                                # 内核主控，提供统一入口
│   ├── options.go                               # 内核配置选项
│   │
│   ├── connection/                              # 连接管理
│   │   ├── websocket.go                         # WebSocket客户端
│   │   ├── heartbeat.go                         # 心跳管理
│   │   └── reconnect.go                         # 断线重连
│   │
│   ├── nat/                                     # NAT探测
│   │   ├── detector.go
│   │   ├── stun.go
│   │   └── strategy.go
│   │
│   ├── p2p/                                     # P2P引擎
│   │   ├── engine.go
│   │   ├── udp_punch.go
│   │   ├── tcp_punch.go
│   │   └── session.go
│   │
│   ├── tun/                                     # 虚拟网卡抽象
│   │   ├── interface.go                         # TUN接口定义
│   │   ├── manager.go                           # TUN管理器
│   │   ├── packet.go                            # 数据包处理
│   │   └── route.go                             # 路由管理
│   │
│   ├── traffic/                                 # 流量调度
│   │   ├── scheduler.go
│   │   ├── lan_direct.go
│   │   ├── p2p_route.go
│   │   └── relay_fallback.go
│   │
│   ├── crypto/                                  # 加密模块
│   │   ├── chacha20.go
│   │   ├── key_exchange.go
│   │   └── session.go
│   │
│   ├── device/                                  # 设备管理
│   │   ├── manager.go
│   │   ├── register.go
│   │   └── sync.go
│   │
│   └── config/                                  # 配置管理
│       ├── manager.go
│       ├── loader.go
│       └── config.go                            # 配置结构体
│
├── protocol/                                    # 通信协议
│   ├── message.go                               # 消息结构体
│   ├── codec.go                                 # 编解码
│   └── crypto.go                                # 协议层加密
│
├── storage/                                     # 存储接口
│   ├── interface.go                             # 存储接口定义
│   ├── badger/                                  # BadgerDB实现
│   │   └── badger.go
│   └── cache/                                   # 内存缓存
│       └── cache.go
│
├── platform/                                    # 平台抽象接口
│   └── interface.go                             # 平台接口定义
│       ├── tun.go                               # TUN设备接口
│       ├── route.go                             # 路由接口
│       ├── service.go                           # 服务接口
│       └── storage.go                           # 存储路径接口
│
├── event/                                       # 事件系统
│   ├── bus.go                                   # 事件总线
│   └── types.go                                 # 事件类型定义
│
├── logger/                                      # 日志组件
│   └── logger.go
│
└── utils/                                       # 通用工具
    ├── ip.go
    ├── net.go
    └── crypto.go

nlink-client-windows/                            # Windows客户端
├── cmd/
│   └── main.go
├── go.mod                                       # 引入 github.com/nlink/core
├── internal/
│   └── platform/                                # Windows平台实现
│       ├── tun_windows.go
│       ├── route_windows.go
│       ├── service_windows.go
│       └── cli/
│           └── commands.go
└── resources/
    └── wintun.dll

nlink-client-linux/                              # Linux客户端
├── cmd/
│   └── main.go
├── go.mod                                       # 引入 github.com/nlink/core
├── internal/
│   └── platform/
│       ├── tun_linux.go
│       ├── route_linux.go
│       ├── service_linux.go
│       └── cli/
│           └── commands.go
└── resources/
    └── nlink.service

nlink-client-android/                            # Android客户端
├── cmd/
│   └── main.go
├── go.mod                                       # 引入 github.com/nlink/core
├── internal/
│   └── platform/
│       ├── tun_android.go
│       ├── service_android.go
│       └── ui/
│           └── main_activity.go
└── resources/
    └── AndroidManifest.xml
│   │
│   └── storage/                  # 数据存储
│       ├── badger/               # BadgerDB封装
│       │   ├── db.go             # 数据库连接
│       │   ├── device.go         # 设备数据
│       │   ├── config.go         # 配置数据
│       │   └── crypto.go         # 加密存储
│       └── cache/                # 内存缓存
│           ├── device_cache.go
│           ├── route_cache.go
│           └── session_cache.go
│
├── pkg/                          # 公共工具包
│   ├── logger/                   # 日志组件
│   ├── utils/                    # 通用工具
│   │   ├── ip.go                 # IP工具
│   │   ├── net.go                # 网络工具
│   │   └── crypto.go             # 加密工具
│   └── version/                  # 版本信息
│
├── configs/                      # 配置文件
│   ├── config.yaml               # 默认配置
│   ├── config.windows.yaml       # Windows配置
│   ├── config.linux.yaml         # Linux配置
│   └── config.android.yaml       # Android配置
│
├── scripts/                      # 构建脚本
│   ├── build-windows.sh          # Windows构建
│   ├── build-linux.sh            # Linux构建
│   └── build-android.sh          # Android构建
│
├── resources/                    # 资源文件
│   ├── windows/                  # Windows资源
│   │   ├── icon.ico
│   │   ├── manifest.xml
│   │   └── wintun/               # Wintun驱动
│   │       ├── wintun-x64.dll
│   │       └── wintun-arm64.dll
│   ├── linux/                    # Linux资源
│   │   └── nlink.service         # systemd服务文件
│   └── android/                  # Android资源
│       ├── AndroidManifest.xml
│       └── res/
│
├── tests/                        # 测试文件
│   ├── unit/                     # 单元测试
│   └── integration/              # 集成测试
│
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

---

## 三、核心模块详细设计

### 3.1 连接管理模块

**职责**：维护与服务端的QUIC长连接，心跳保活，断线重连

#### 3.1.1 连接状态机

```
                    ┌─────────────┐
         ┌─────────►│   初始化    │◄────────┐
         │          │  (Init)     │         │
         │          └──────┬──────┘         │
         │                 │                │
         │                 ▼                │
         │          ┌─────────────┐         │
         │          │  连接中     │         │
         │          │ (Connecting)│         │
         │          └──────┬──────┘         │
         │                 │                │
    重连失败              连接成功            │
         │                 ▼                │
         │          ┌─────────────┐         │
         │    ┌────►│   已连接    │         │
         │    │     │ (Connected) │         │
         │    │     └──────┬──────┘         │
         │    │            │                │
         │    │    收到心跳响应/数据         │
         │    │            │                │
         │    │            ▼                │
         │    │     ┌─────────────┐         │
         │    └─────┤   在线      │─────────┘
         │          │  (Online)   │  心跳超时
         │          └──────┬──────┘
         │                 │
         │            连接断开
         │                 ▼
         │          ┌─────────────┐
         └──────────┤  离线重连   │
                    │ (Reconnect) │
                    └─────────────┘
```

#### 3.1.2 心跳机制

| 参数 | 值 | 说明 |
|------|-----|------|
| 心跳周期 | 3秒 | 固定间隔发送 |
| 超时判定 | 9秒 | 连续3次未收到响应 |
| 重连间隔 | 指数退避 | 1s → 2s → 4s → 8s → 最大30s |
| 最大重试 | 无限 | 后台持续重连 |

**心跳消息说明**：
- 心跳消息仅携带 `timestamp`，不携带设备信息（设备信息在 auth 时已更新）
- 服务端仅更新缓存 `last_seen`，不做数据库写操作

#### 3.1.3 核心代码结构

```go
// kernel/connection/quic.go
type QUICClient struct {
    serverURL   string
    token       string
    deviceKey   string
    deviceID    string  // 内部ID（QUIC协议路由用，int64转string）
    deviceCode  string  // [V2.0新增] 业务Code（展示用，格式 DEV_ULID）
    deviceName  string
    lanIP       string
    osType      int
    virtualIP   string
    onReconnect func()

    state    ConnState
    handlers map[string][]MessageHandler
    mu       sync.RWMutex
    stopCh   chan struct{}

    conn   quic.Connection
    stream quic.Stream

    heartbeatInterval    time.Duration
    heartbeatTimeout     time.Duration
    reconnectInterval    time.Duration
    maxReconnectInterval time.Duration
}

type ConnState int

const (
    StateInit ConnState = iota
    StateConnecting
    StateConnected
    StateOnline
    StateReconnecting
)

func NewQUICClient(serverURL, token, deviceKey, deviceName, lanIP string, osType int) *QUICClient
func (c *QUICClient) Connect() error
func (c *QUICClient) Send(msg *Message) error
func (c *QUICClient) Close() error
func (c *QUICClient) RegisterHandler(msgType string, handler MessageHandler)
func (c *QUICClient) SetOnReconnect(fn func())
```

### 3.2 NAT探测模块

**职责**：识别本机NAT类型，为P2P打洞选择最佳策略

#### 3.2.1 NAT类型判定流程

```
┌─────────────┐
│   开始探测   │
└──────┬──────┘
       │
       ▼
┌─────────────────┐
│ 向STUN服务器A   │
│ 发送绑定请求     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐     ┌─────────────┐
│ 收到响应?       │──否─►│ 无法探测NAT │
│ (获取公网IP1)   │      │ 类型未知    │
└────────┬────────┘      └─────────────┘
         │是
         ▼
┌─────────────────┐
│ 向STUN服务器B   │
│ 发送绑定请求     │
└────────┬────────┘
         │
         ▼
┌─────────────────┐     ┌─────────────┐
│ 收到响应?       │──否─►│ 端口限制NAT │
│ (获取公网IP2)   │      │             │
└────────┬────────┘      └─────────────┘
         │是
         ▼
┌─────────────────┐
│ IP1 == IP2 ?    │
└────────┬────────┘
    │是      │否
    ▼        ▼
┌─────────┐  ┌─────────────┐
│ 锥形NAT │  │ 对称NAT     │
└─────────┘  └─────────────┘
```

#### 3.2.2 NAT类型与策略对应

| NAT类型 | 特征 | 打洞策略 | 预期成功率 |
|---------|------|----------|-----------|
| 锥形NAT | 端口映射固定 | UDP直接打洞 | >90% |
| 端口限制NAT | 端口随目标变化 | UDP+TCP双路 | ~70% |
| 对称NAT | 每次映射不同端口 | TCP兜底穿透 | ~40% |
| 未知类型 | 探测失败 | TCP兜底 | ~30% |

### 3.3 P2P引擎模块

**职责**：执行NAT打洞，建立端到端直连通道

#### 3.3.1 P2P连接建立流程

```
DeviceA                          Server                         DeviceB
  │                               │                              │
  │──①发起P2P请求───────────────►│                              │
  │  (目标DeviceB_ID)             │                              │
  │                               │──②检查B在线状态─────────────►│
  │                               │◄──③B同意并返回NAT信息──────│
  │                               │                              │
  │◄──④返回B的公网信息────────────│                              │
  │  (IP, Port, NAT类型)          │                              │
  │                               │                              │
  │──⑤发送UDP探测包───────────────┼─────────────────────────────►│
  │◄──⑥发送UDP探测包──────────────┼──────────────────────────────│
  │                               │                              │
  │◄════════════⑦双向打洞═══════════════►│
  │                               │                              │
  │──⑧打洞成功───────────────────►│◄──⑨打洞成功────────────────│
  │                               │                              │
  │◄════════════⑩P2P直连通道════════════►│
```

#### 3.3.2 打洞超时处理

| 阶段 | 超时时间 | 失败处理 |
|------|---------|----------|
| 信令协商 | 5秒 | 重试1次 |
| UDP打洞 | 5秒 | 切换TCP打洞 |
| TCP打洞 | 10秒 | 触发中转降级 |
| 静默重试 | 30分钟 | 后台自动重试 |

### 3.4 虚拟网卡模块

**职责**：创建TUN虚拟网卡，接管虚拟内网流量

#### 3.4.1 平台适配实现

| 平台 | 实现方式 | 驱动/接口 |
|------|---------|----------|
| Windows | Wintun驱动 | wintun.dll |
| Linux | 系统TUN设备 | /dev/net/tun |
| Android | VpnService | Android系统API |

#### 3.4.2 虚拟网卡配置

| 参数 | 默认值 | 说明 |
|------|--------|------|
| MTU | 1400 | 预留加密头空间 |
| 网段 | 10.200.0.0/16 | 默认虚拟内网网段 |
| 路由 | 0.0.0.0/0 → TUN | 接管所有流量 |
| DNS | 不修改 | 保持系统DNS |

#### 3.4.3 数据包处理流程

```
┌─────────────────────────────────────────────────────────────┐
│                      数据包处理流程                          │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  发送方向 (本地应用 → 虚拟内网)                              │
│  ───────────────────────────────                            │
│                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌────────┐│
│  │ 本地应用  │───►│ TUN网卡  │───►│ 路由判定 │───►│ 加密   ││
│  └──────────┘    └──────────┘    └──────────┘    └───┬────┘│
│                                                      │     │
│                              ┌───────────────────────┘     │
│                              ▼                             │
│                       ┌──────────────┐                     │
│                       │  发送方式选择 │                     │
│                       └───────┬──────┘                     │
│              ┌────────────────┼────────────────┐           │
│              ▼                ▼                ▼           │
│        ┌──────────┐    ┌──────────┐    ┌──────────┐       │
│        │局域网直连│    │ P2P直连  │    │ 中转发送 │       │
│        └──────────┘    └──────────┘    └──────────┘       │
│                                                             │
│  接收方向 (虚拟内网 → 本地应用)                              │
│  ───────────────────────────────                            │
│                                                             │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐    ┌────────┐│
│  │ 网络接收  │───►│ 解密     │───►│ TUN网卡  │───►│本地应用││
│  └──────────┘    └──────────┘    └──────────┘    └────────┘│
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 3.5 流量调度模块

**职责**：智能选择最优传输路径，自动降级保障通信

#### 3.5.1 三级调度策略

```
目标虚拟IP流量
      │
      ▼
┌─────────────────────────────────────┐
│ 第一步：局域网直连判定               │
│ - 同网段设备?                        │
│ - ARP探测可达?                       │
└───────────────┬─────────────────────┘
        是      │      否
        ▼       │       ▼
┌───────────┐   │   ┌─────────────────────────────────────┐
│ 本地ARP   │   │   │ 第二步：P2P直连判定                  │
│ 直接通信  │   │   │ - 已有P2P连接?                       │
└───────────┘   │   │ - 打洞成功?                          │
                │   └───────────────┬─────────────────────┘
                │           是      │      否
                │           ▼       │       ▼
                │   ┌───────────┐   │   ┌─────────────────┐
                │   │ P2P直连   │   │   │ 第三步：中转兜底 │
                │   │ 加密传输  │   │   │ 服务端转发密文   │
                │   └───────────┘   │   └─────────────────┘
                │                   │
                │   (后台静默重试   │
                │    P2P直连)       │
```

#### 3.5.2 路径切换触发条件

| 场景 | 当前路径 | 切换目标 | 切换延迟 |
|------|---------|---------|---------|
| 检测到同网段设备 | P2P/中转 | 局域网直连 | <100ms |
| P2P打洞成功 | 中转 | P2P直连 | <50ms |
| P2P连接断开 | P2P直连 | 中转 | <1s |
| 网络切换(WiFi/4G) | 任意 | 重新判定 | <3s |

### 3.6 加密模块

**职责**：端到端加密，保障通信安全

#### 3.6.1 加密方案

| 层级 | 算法 | 用途 |
|------|------|------|
| 密钥协商 | X25519 + ECDH | 安全交换会话密钥 |
| 数据加密 | ChaCha20-Poly1305 | 高速AEAD加密 |
| 完整性校验 | Poly1305 MAC | 防篡改 |

#### 3.6.2 密钥管理

```
┌─────────────────────────────────────────────────────────────┐
│                      密钥生命周期                            │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  设备首次启动                                                │
│       │                                                     │
│       ▼                                                     │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐     │
│  │ 生成设备密钥 │───►│ 持久化存储  │───►│ 向服务端注册 │     │
│  │ (Ed25519)   │    │ (BadgerDB)  │    │ (公钥上传)   │     │
│  └─────────────┘    └─────────────┘    └─────────────┘     │
│                                                             │
│  建立P2P连接时                                               │
│       │                                                     │
│       ▼                                                     │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐     │
│  │ ECDH密钥交换 │───►│ 派生会话密钥 │───►│ 会话期间使用 │     │
│  │ (X25519)    │    │ (HKDF-SHA256)│    │ (ChaCha20)  │     │
│  └─────────────┘    └─────────────┘    └─────────────┘     │
│                                                             │
│  会话结束                                                    │
│       │                                                     │
│       ▼                                                     │
│  ┌─────────────┐                                            │
│  │ 销毁会话密钥 │                                            │
│  │ (内存清理)  │                                            │
│  └─────────────┘                                            │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### 3.7 设备管理模块

**职责**：设备注册、虚拟IP管理、状态同步

#### 3.7.1 设备注册流程（Token认证模式）

```
Client                          Server
  │                               │
  │──①建立 QUIC 连接─────────────►│
  │                               │
  │──②打开信令流（首字节 0x01）───►│
  │                               │
  │──③发送 auth 消息─────────────►│
  │   {token, device_key,         │
  │    device_name, lan_ip,       │
  │    os_type}                   │
  │                               │
  │◄──④验证 Token + 查找/注册设备─│
  │   返回 {device_id, assigned_ip}│
  │                               │
  │──⑤启动心跳（每3秒）──────────►│
  │   {timestamp}                 │
  │                               │
  │◄──⑥心跳响应──────────────────│
  │   {timestamp}                 │
```

**认证机制**：
- 客户端通过 QUIC 信令流发送 auth 消息
- 消息格式：4字节大端序长度前缀 + JSON
- auth 消息携带：token（认证令牌）、device_key（设备唯一标识）、device_name（设备名称）、lan_ip（局域网IP）、os_type（操作系统类型）
- 服务端验证 Token 后，根据 device_key 查找设备，不存在则注册新设备
- 返回 device_id（数据库自增ID）和 assigned_ip（已分配的虚拟IP）
- 心跳仅发送 timestamp，不携带设备信息

#### 3.7.2 虚拟IP申请流程

| 步骤 | 操作 | 说明 |
|------|------|------|
| 1 | 用户配置 | 指定目标虚拟IP |
| 2 | 本地校验 | 检查网段合法性 |
| 3 | 服务端申请 | 提交IP申请请求 |
| 4 | 服务端校验 | 查重+网段白名单 |
| 5 | 分配结果 | 成功/冲突/调整 |
| 6 | 本地配置 | 写入TUN网卡 |

---

## 四、平台适配层设计

### 4.1 平台接口定义

```go
// platform/interface/tun.go
type TUNInterface interface {
    Create(name string, ip net.IP, mtu int) (Device, error)
    Close() error
    Read(buf []byte) (int, error)
    Write(buf []byte) (int, error)
    SetMTU(mtu int) error
}

// platform/interface/route.go
type RouteInterface interface {
    AddRoute(subnet *net.IPNet, gateway net.IP) error
    DeleteRoute(subnet *net.IPNet) error
    GetRoutes() ([]Route, error)
    Cleanup() error
}

// platform/interface/service.go
type ServiceInterface interface {
    Install() error
    Uninstall() error
    Start() error
    Stop() error
    Restart() error
    Status() (ServiceStatus, error)
}

// platform/interface/storage.go
type StorageInterface interface {
    GetDataDir() string
    GetConfigPath() string
    GetLogPath() string
}
```

### 4.2 Windows平台实现

#### 4.2.1 Wintun驱动集成

```go
// platform/windows/tun_windows.go
type WintunDevice struct {
    adapter wintun.Adapter
    session wintun.Session
    name    string
    ip      net.IP
    mtu     int
}

func (d *WintunDevice) Create(name string, ip net.IP, mtu int) error {
    // 加载wintun.dll
    // 创建虚拟网卡适配器
    // 配置IP地址和MTU
    // 启动数据包会话
}

func (d *WintunDevice) Read(buf []byte) (int, error) {
    // 从Wintun会话读取数据包
}

func (d *WintunDevice) Write(buf []byte) (int, error) {
    // 向Wintun会话写入数据包
}
```

#### 4.2.2 Windows服务托管

```go
// platform/windows/service_windows.go
func RunAsService() error {
    // 检查是否以服务方式运行
    // 注册服务主函数
    // 处理服务控制请求(启动/停止/暂停)
}

func InstallService() error {
    // 创建Windows服务
    // 设置开机自启
    // 配置服务依赖
}
```

#### 4.2.3 Windows CLI设计

```bash
# 基本命令
nlink.exe start --token <TOKEN>    # 使用Token启动服务
nlink.exe stop                     # 停止服务
nlink.exe status                   # 查看状态
nlink.exe restart                  # 重启服务

# 服务管理
nlink.exe service install         # 安装为Windows服务
nlink.exe service uninstall       # 卸载服务
nlink.exe service start           # 启动服务
nlink.exe service stop            # 停止服务

# 配置命令
nlink.exe config set server ws://example.com:8080
nlink.exe config set vip 10.200.1.100
nlink.exe config show              # 显示配置

# 设备管理
nlink.exe devices                 # 列出在线设备
nlink.exe logs                    # 查看日志
nlink.exe logs -f                 # 实时日志
```

### 4.3 Linux平台实现

#### 4.3.1 TUN设备操作

```go
// platform/linux/tun_linux.go
type LinuxTUN struct {
    fd   int
    name string
    ip   net.IP
    mtu  int
}

func (t *LinuxTUN) Create(name string, ip net.IP, mtu int) error {
    // 打开/dev/net/tun
    // 配置TUN设备名称
    // 设置IP地址
    // 启用网卡
}
```

#### 4.3.2 systemd服务集成

```ini
; resources/linux/nlink.service
[Unit]
Description=NLink P2P VPN Client
After=network.target

[Service]
Type=simple
ExecStart=/usr/local/bin/nlink-client --config /etc/nlink/config.yaml
Restart=always
RestartSec=5
User=root

[Install]
WantedBy=multi-user.target
```

#### 4.3.3 Linux CLI设计

```bash
# 基本命令
nlink start          # 启动服务
nlink stop           # 停止服务
nlink status         # 查看状态
nlink restart        # 重启服务

# 配置命令
nlink config set server ws://example.com:8080
nlink config set vip 10.200.1.100
nlink config show    # 显示配置

# 设备管理
nlink devices        # 列出在线设备
nlink logs           # 查看日志
nlink logs -f        # 实时日志
```

### 4.4 Android平台实现

#### 4.4.1 VpnService集成

```go
// platform/android/tun_android.go
type AndroidVPN struct {
    service vpn.Service
    iface   *vpn.Interface
}

func (v *AndroidVPN) Create(ip net.IP, mtu int) error {
    // 创建VpnService.Builder
    // 配置虚拟网卡地址
    // 添加路由规则
    // 建立VPN连接
}
```

#### 4.4.2 省电策略适配

| 策略 | 实现方式 |
|------|---------|
| 忽略电池优化 | 引导用户设置 |
| 前台服务 | 持续通知保活 |
| 唤醒锁 | 网络操作保持 |
| 后台白名单 | 系统设置申请 |

#### 4.4.3 Android UI设计

```
┌─────────────────────────────────────────────┐
│  NLink                           [设置图标] │
├─────────────────────────────────────────────┤
│                                             │
│         ┌─────────────┐                    │
│         │             │                    │
│         │   大开关    │  [连接/断开]       │
│         │             │                    │
│         └─────────────┘                    │
│                                             │
│  状态: 已连接                               │
│  虚拟IP: 10.200.1.100                       │
│  延迟: 15ms                                 │
│                                             │
│  ─────────── 在线设备 ───────────          │
│  ┌─────────────────────────────────────┐   │
│  │ 📱 手机A      10.200.1.101   ●在线  │   │
│  │ 💻 电脑B      10.200.1.102   ●在线  │   │
│  │ 📱 手机C      10.200.1.103   ○离线  │   │
│  └─────────────────────────────────────┘   │
│                                             │
│  ─────────── 今日流量 ───────────          │
│  ↑ 上传: 120 MB                             │
│  ↓ 下载: 85 MB                              │
│                                             │
└─────────────────────────────────────────────┘
```

### 4.5 Web/H5平台实现

#### 4.5.1 平台特殊性

Web平台与原生客户端有本质区别：

| 能力 | 原生客户端 | Web/H5客户端 |
|------|-----------|--------------|
| 虚拟网卡 | ✅ TUN设备 | ❌ 浏览器不允许 |
| P2P打洞 | ✅ UDP/TCP直接打洞 | ❌ 无此能力 |
| 本地存储 | ✅ BadgerDB | ⚠️ IndexedDB |
| 后台运行 | ✅ 系统服务 | ❌ 标签页关闭即停 |
| 全流量接管 | ✅ 系统路由 | ❌ 无法做到 |

因此Web端定位为**纯管理后台**，只做配置操作，不执行任何网络通信。

#### 4.5.2 技术栈选型

| 模块 | 方案 | 说明 |
|------|------|------|
| 前端框架 | Vue 3 (Composition API) | 轻量、生态好 |
| 构建工具 | Vite 6.x | 快速、HMR好 |
| CSS框架 | Tailwind CSS 4 | 原子化CSS，响应式适配 |
| HTTP请求 | Axios 1.x | 请求拦截、Token注入 |
| 状态管理 | Pinia | Vue3官方推荐 |
| 路由 | Vue Router 4 | 登录守卫 |
| 本地存储 | Dexie.js 4.x | IndexedDB友好封装 |
| 图标 | Material Symbols Outlined | Google Fonts CDN引入 |
| 字体 | Inter + Work Sans | Google Fonts CDN引入 |
| 开发语言 | JavaScript (ES6+) | 不使用TypeScript |

#### 4.5.3 H5适配方案

```
适配策略：
├── 布局：Tailwind CSS 响应式工具类（max-w-md mx-auto 居中容器）
├── 断点：移动端优先，max-width: 448px 限制最大宽度
├── 安全区域：CSS env(safe-area-inset-bottom) 适配刘海屏/底部横条
├── 触摸：active: 前缀实现触摸反馈，transition-transform 过渡动画
├── 键盘：input focus 状态样式适配
└── 浏览器兼容：iOS Safari / Android Chrome / 微信内置浏览器
```

#### 4.5.4 Web端UI设计

**移动端布局（H5）**：
```
┌──────────────────────────────┐
│  NLink 管理端       [退出]   │
├──────────────────────────────┤
│                              │
│  ┌────────────────────────┐  │
│  │ 🏠 设备A - 家里电脑     │  │
│  │ 10.10.0.1  ● 在线      │  │
│  │ [加入组网] [配置转发]   │  │
│  └────────────────────────┘  │
│                              │
│  ┌────────────────────────┐  │
│  │ 💻 设备B - 家里NAS      │  │
│  │ 10.10.0.2  ○ 离线      │  │
│  │ [已在组网] [配置转发]   │  │
│  └────────────────────────┘  │
│                              │
├──────────────────────────────┤
│ [设备] [组网] [转发] [我的]  │
└──────────────────────────────┘
```

**桌面端布局（PC）**：
```
┌──────────────────────────────────────────────────────────┐
│  NLink 管理端                              [admin@xx] [退出] │
├──────────┬───────────────────────────────────────────────┤
│          │                                               │
│  侧边栏  │  ┌─ 设备列表 ─┬─ 组网管理 ─┬─ 端口转发 ─┐   │
│          │  │                                            │
│ 设备列表 │  │  设备A - 家里电脑    ● 在线               │
│ 组网管理 │  │  内网: 192.168.1.10                        │
│ 端口转发 │  │  公网: 120.36.xx.xx                        │
│ 个人中心 │  │  NAT: 锥形NAT                              │
│          │  │  [加入组网]  [配置端口转发]                │
│          │  │                                            │
│          │  │  设备B - 公司电脑    ● 在线               │
│          │  │  内网: 10.0.0.5                            │
│          │  │  公网: 202.108.xx.xx                       │
│          │  │  组网IP: 10.10.0.2                         │
│          │  │  [移出组网]  [配置端口转发]                │
│          │  └────────────────────────────────────────────┘
│          │                                               │
└──────────┴───────────────────────────────────────────────┘
```

---

## 五、数据存储设计

### 5.1 BadgerDB存储结构

```
BadgerDB Key-Value 设计

Key前缀设计:
├── device:      设备相关数据
├── config:      配置数据
├── network:     网络缓存
├── crypto:      加密密钥
└── log:         本地日志索引

具体Key定义:
┌─────────────────────────┬──────────────────────────────┐
│ Key                     │ Value                        │
├─────────────────────────┼──────────────────────────────┤
│ device:id               │ 全局DeviceID                 │
│ device:private_key      │ Ed25519私钥(加密存储)         │
│ device:public_key       │ Ed25519公钥                  │
│ device:alias            │ 设备别名                     │
│ device:created_at       │ 创建时间                     │
├─────────────────────────┼──────────────────────────────┤
│ config:server_url       │ 服务端地址                   │
│ config:virtual_ip       │ 虚拟IP配置                   │
│ config:subnet           │ 子网掩码                     │
│ config:mtu              │ MTU配置                      │
│ config:auto_start       │ 开机自启                     │
├─────────────────────────┼──────────────────────────────┤
│ network:peers           │ 已知节点列表                 │
│ network:nat_type        │ 本机NAT类型                  │
│ network:last_connect    │ 上次连接时间                 │
├─────────────────────────┼──────────────────────────────┤
│ crypto:session_key      │ 当前会话密钥(内存缓存)        │
│ crypto:trusted_keys     │ 可信设备公钥列表              │
└─────────────────────────┴──────────────────────────────┘
```

### 5.2 内存缓存设计

```go
// storage/cache/device_cache.go
type DeviceCache struct {
    onlineDevices map[string]*PeerInfo  // DeviceID -> PeerInfo
    routeTable    map[string]string     // VirtualIP -> DeviceID
    p2pSessions   map[string]*P2PSession // DeviceID -> Session
    mu            sync.RWMutex
}

type PeerInfo struct {
    DeviceCode  string  // [V2.0新增] 业务Code（如 DEV_01HZXJ8K...）
    DeviceID    string  // 内部ID（QUIC/P2P通信用）
    VirtualIP   net.IP
    PublicIP    net.IP
    PublicPort  int
    NATType     string
    LastSeen    time.Time
    IsDirect    bool  // 是否直连
    Latency     time.Duration
}
```

---

## 六、核心流程时序图

### 6.1 客户端启动完整流程

```
User/UI                    Client                    Kernel                   Server
   │                         │                        │                        │
   │──①点击启动─────────────►│                        │                        │
   │                         │                        │                        │
   │                         │──②加载BadgerDB配置────►│                        │
   │                         │◄──返回配置─────────────│                        │
   │                         │                        │                        │
   │                         │──③初始化内核──────────►│                        │
   │                         │                        │                        │
   │                         │                        │──④加载本地密钥────────►│
   │                         │                        │◄──返回密钥────────────│
   │                         │                        │                        │
   │                         │                        │──⑤连接QUIC────────────►│
   │                         │                        │◄──连接成功────────────│
   │                         │                        │                        │
   │                         │                        │──⑥发送auth认证────────►│
   │                         │                        │   (携带 token, device_key,
   │                         │                        │    device_name, lan_ip, os_type)
   │                         │                        │◄──返回DeviceID+IP─────│
   │                         │                        │                        │
   │                         │                        │──⑦创建TUN网卡────────►│
   │                         │                        │◄──网卡就绪────────────│
   │                         │                        │                        │
   │                         │                        │──⑧配置系统路由───────►│
   │                         │                        │◄──路由配置完成────────│
   │                         │                        │                        │
   │                         │                        │──⑨启动心跳───────────►│
   │                         │                        │   (心跳仅发送 timestamp)
   │                         │                        │                        │
   │                         │◄──⑩启动完成───────────│                        │
   │◄──⑪显示状态────────────│                        │                        │
```

### 6.2 跨设备通信流程

```
AppA                      ClientA                   ClientB                      AppB
  │                         │                         │                          │
  │──①发送数据─────────────►│                         │                          │
  │  (目标: 10.200.1.102)   │                         │                          │
  │                         │                         │                          │
  │                         │──②TUN接收数据包────────►│                          │
  │                         │                         │                          │
  │                         │──③路由判定─────────────►│                          │
  │                         │  (查路由表/缓存)         │                          │
  │                         │                         │                          │
  │                         │◄──返回路径类型──────────│                          │
  │                         │                         │                          │
  │                         │──④按路径发送───────────►│                          │
  │                         │  (直连/P2P/中转)         │                          │
  │                         │                         │                          │
  │                         │                         │──⑤接收数据包───────────►│
  │                         │                         │  (解密/校验)             │
  │                         │                         │                          │
  │                         │                         │──⑥写入TUN──────────────►│
  │                         │                         │                          │
  │                         │                         │                          │──⑦应用接收
```

### 6.3 网络切换恢复流程

```
Client                          Server
  │                               │
  │──①网络断开检测───────────────►│
  │  (心跳超时/连接断开)          │
  │                               │
  │──②标记所有P2P连接断开─────────│
  │                               │
  │──③尝试重新连接────────────────│
  │                               │
  │◄──④新网络连接成功────────────│
  │                               │
  │──⑤重新注册设备───────────────►│
  │◄──⑥恢复在线状态──────────────│
  │                               │
  │──⑦重新建立P2P连接────────────│
  │  (后台静默重连)               │
  │                               │
  │◄──⑧恢复通信──────────────────│
```

---

## 七、性能设计

### 7.1 性能指标

| 指标 | 目标值 | 测试方法 |
|------|--------|----------|
| 客户端启动时间 | ≤3秒 | 端到端计时 |
| 首次连接耗时 | ≤5秒 | 注册+网卡创建 |
| NAT探测耗时 | ≤2秒 | 单设备测试 |
| P2P打洞耗时 | ≤5秒 | 双设备测试 |
| 网络切换恢复 | ≤3秒 | 断网重连测试 |
| 内存占用 | ≤100MB | 资源监控 |
| CPU占用 | ≤5% | 空闲状态 |
| 网络延迟增加 | ≤5ms | 对比直连 |
| 吞吐损耗 | ≤10% | 带宽测试 |

### 7.2 资源优化策略

| 优化点 | 策略 |
|--------|------|
| 内存优化 | 对象池复用、及时释放、流式处理 |
| CPU优化 | 异步IO、批量处理、避免忙等待 |
| 网络优化 | 连接复用、压缩传输、智能路由 |
| 电量优化 | 心跳合并、批量处理、后台降频 |

---

## 八、安全设计

### 8.1 安全措施清单

| 安全层面 | 措施 | 实现方式 |
|----------|------|----------|
| 本地存储 | 加密存储 | BadgerDB+AES-256-GCM |
| 密钥保护 | 私钥不出库 | 内存中使用，不落盘明文 |
| 通信加密 | 端到端加密 | ChaCha20-Poly1305 |
| 身份认证 | 设备证书 | Ed25519签名验证 |
| 防重放攻击 | 时间戳+nonce | 消息唯一性校验 |

### 8.2 密钥安全

```
密钥存储安全:
┌─────────────────────────────────────────────────────────────┐
│                                                             │
│  设备私钥 (Ed25519)                                         │
│       │                                                     │
│       ▼                                                     │
│  ┌─────────────────────────────────────────────┐           │
│  │ 生成时: 内存中生成                          │           │
│  │                                             │           │
│  │ 存储时: AES-256-GCM加密                     │           │
│  │         ↓                                   │           │
│  │         加密密钥派生自:                     │           │
│  │         - 设备硬件信息                      │           │
│  │         - 随机盐值                          │           │
│  │                                             │           │
│  │ 使用时: 解密后驻留内存                      │           │
│  │         程序退出自动清理                    │           │
│  └─────────────────────────────────────────────┘           │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

---

## 九、异常处理与自愈

### 9.1 故障场景与应对

| 故障场景 | 影响 | 自愈策略 | 恢复时间 |
|----------|------|----------|---------|
| 服务端断开 | 无法注册/心跳 | 指数退避重连 | <30s |
| P2P连接断开 | 流量走中转 | 后台静默重试 | <30min |
| TUN网卡异常 | 流量不通 | 重建网卡 | <5s |
| 网络切换 | 连接中断 | 自动重连 | <3s |
| 配置损坏 | 启动失败 | 恢复默认配置 | <1s |

### 9.2 异常处理流程

```
异常检测
    │
    ▼
┌─────────────────┐
│ 分类异常类型    │
└────────┬────────┘
         │
    ┌────┴────┬────────┬────────┬────────┐
    ▼         ▼        ▼        ▼        ▼
┌───────┐ ┌───────┐ ┌───────┐ ┌───────┐ ┌───────┐
│网络异常│ │服务异常│ │配置异常│ │资源异常│ │未知异常│
└───┬───┘ └───┬───┘ └───┬───┘ └───┬───┘ └───┬───┘
    │         │         │         │         │
    ▼         ▼         ▼         ▼         ▼
  重连      重试      恢复默认   释放资源   记录日志
  退避      降级      配置       重启       上报
```

---

## 十、配置管理

### 10.1 配置文件结构

```yaml
# configs/config.yaml
client:
  device_alias: "MyDevice"      # 设备别名
  auto_start: true              # 开机自启

server:
  signal_url: "wss://nlink.example.com:8080"  # 信令服务器
  reconnect_interval: 5         # 重连间隔(秒)
  max_reconnect_interval: 30    # 最大重连间隔

auth:
  token: ""                     # 认证Token(命令行传入优先)
  token_file: ""                # Token文件路径

network:
  virtual_ip: "10.200.1.100"    # 虚拟IP(空则自动分配)
  subnet: "10.200.0.0/16"       # 虚拟网段
  mtu: 1400                     # MTU大小
  dns_override: false           # 是否覆盖DNS

p2p:
  enable_udp: true              # 启用UDP打洞
  enable_tcp: true              # 启用TCP打洞
  punch_timeout: 5              # 打洞超时(秒)
  retry_interval: 30            # 重试间隔(分钟)

crypto:
  key_rotation_interval: 3600   # 密钥轮换间隔(秒)

log:
  level: "info"                 # 日志级别
  max_size: 50                  # 单文件大小(MB)
  max_backups: 5                # 保留文件数
  max_age: 30                   # 保留天数
```

---

## 十一、上线验收清单

| 序号 | 验收项 | 验收标准 | 状态 |
|------|--------|----------|------|
| 1 | 跨平台编译 | Windows/Linux/Android均可编译 | ☐ |
| 2 | Windows安装 | 静默安装，自动安装Wintun驱动 | ☐ |
| 3 | Linux安装 | systemd服务正常，命令行可用 | ☐ |
| 4 | Android安装 | APK安装正常，VpnService授权 | ☐ |
| 5 | 设备注册 | 首次启动正常注册获取DeviceID | ☐ |
| 6 | 虚拟IP配置 | 自定义IP/自动分配均正常 | ☐ |
| 7 | TUN网卡创建 | 三端均能创建并配置网卡 | ☐ |
| 8 | NAT探测 | 准确识别NAT类型 | ☐ |
| 9 | P2P打洞 | 锥形NAT成功率>90% | ☐ |
| 10 | 流量调度 | 三级调度自动切换正常 | ☐ |
| 11 | 加密通信 | 端到端加密有效 | ☐ |
| 12 | 心跳保活 | 3秒心跳，断线自动重连 | ☐ |
| 13 | 网络切换 | WiFi/4G切换无感恢复 | ☐ |
| 14 | 后台常驻 | 7×24小时稳定运行 | ☐ |
| 15 | 资源占用 | 内存≤100MB，CPU≤5% | ☐ |
| 16 | 本地存储 | BadgerDB加密存储正常 | ☐ |

---

## 十二、附录

### 12.1 消息协议格式

```json
{
  "version": "1.0",
  "type": "DATA_PACKET",
  "device_id": "abc123def456",
  "timestamp": 1700000000,
  "sequence": 12345,
  "payload": {
    "src_ip": "10.200.1.100",
    "dst_ip": "10.200.1.101",
    "data": "base64_encoded_encrypted_data"
  },
  "signature": "ed25519_signature"
}
```

**Auth 消息（客户端 → 服务端）：**
```json
{
  "type": "auth",
  "payload": {
    "token": "jwt_token_string",
    "device_key": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "device_name": "我的电脑",
    "lan_ip": "192.168.1.100",
    "os_type": 1
  }
}
```

**Auth 响应（服务端 → 客户端）：**
```json
{
  "type": "auth_resp",
  "payload": {
    "success": true,
    "device_id": 1,
    "device_code": "DEV_01HZXJ8K9V2Q3R4S5T6U7V8W9X",
    "assigned_ip": "10.200.0.2"
  }
}
```

**Heartbeat 消息（客户端 → 服务端）：**
```json
{
  "type": "heartbeat",
  "device_id": 1,
  "payload": {
    "timestamp": 1710000000000
  }
}
```

**Heartbeat 响应（服务端 → 客户端）：**
```json
{
  "type": "heartbeat_resp",
  "payload": {
    "timestamp": 1710000000000
  }
}
```

### 12.2 错误码定义

| 错误码 | 含义 | 处理建议 |
|--------|------|----------|
| 1001 | 设备未注册 | 重新注册 |
| 1002 | IP冲突 | 更换虚拟IP |
| 1003 | 认证失败 | 检查密钥 |
| 1004 | 网络不可达 | 检查网络 |
| 1005 | TUN创建失败 | 检查权限/驱动 |
| 1006 | P2P打洞失败 | 使用中转 |
| 1007 | 配置错误 | 恢复默认配置 |

### 12.3 关键依赖库

| 依赖 | 版本 | 用途 |
|------|------|------|
| gorilla/websocket | v1.5+ | WebSocket客户端 |
| dgraph-io/badger/v4 | v4.0+ | 本地存储 |
| golang.org/x/crypto | latest | 加密算法 |
| github.com/songgao/water | latest | TUN设备(跨平台) |
| go.uber.org/zap | v1.24+ | 日志组件 |
| gopkg.in/natefinch/lumberjack.v2 | latest | 日志轮转 |

---

**文档版本**：V1.0  
**最后更新**：2026-05-06  
**文档状态**：已审核，可进入开发阶段
