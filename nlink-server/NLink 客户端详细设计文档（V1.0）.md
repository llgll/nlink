# NLink 去中心化P2P虚拟内网系统 - 客户端详细设计文档（V1.0）

**文档类型**：客户端 · 技术详细设计文档（DD）

**适配项目**：NLink P2P 虚拟内网组网系统

**运行环境**：Windows / Linux / Android

**开发语言**：Golang

**核心约束**：跨平台统一内核、BadgerDB加密存储、TUN虚拟网卡、后台常驻

---

## 1. 总体设计说明

### 1.1 设计目标

客户端作为NLink系统的边缘节点，负责创建TUN虚拟网卡、建立P2P直连通道、智能调度流量、保障跨设备内网通信。整体轻量化低资源占用，支持Windows/Linux/Android三平台，7×24小时后台稳定运行，网络切换无感恢复。

### 1.2 设计原则（强制遵守）

- **跨平台统一**：三端共用同一Go内核，平台适配层隔离差异
- **低资源优先**：内存占用≤100MB，CPU空闲≤5%，适配低配设备
- **后台常驻优先**：系统服务托管，崩溃自启，网络切换自动恢复
- **安全优先**：本地数据加密存储，端到端加密通信
- **无感体验优先**：自动路由、自动打洞、自动降级，零人工干预

### 1.3 外围依赖清单（固定不变）

- 本地存储：BadgerDB嵌入式KV数据库，加密存储密钥和配置
- 虚拟网卡：
  - Windows: Wintun驱动
  - Linux: /dev/net/tun
  - Android: VpnService
- 通信：WebSocket长连接 + UDP/TCP P2P直连
- 加密：Ed25519签名 + X25519密钥交换 + ChaCha20-Poly1305加密

---

## 2. 整体架构详细设计

### 2.1 模块化架构设计

采用 **公共模块 + 平台实现** 的架构模式：

```
┌─────────────────────────────────────────────────────────────────┐
│                     各平台客户端                                 │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────────────┐  │
│  │   Windows    │  │    Linux     │  │       Android        │  │
│  │   客户端     │  │   客户端     │  │       客户端         │  │
│  └──────┬───────┘  └──────┬───────┘  └──────────┬───────────┘  │
│         │                 │                     │              │
│         └─────────────────┼─────────────────────┘              │
│                           │                                    │
│              ┌────────────┴────────────┐                       │
│              │  github.com/nlink/core   │                       │
│              │      公共核心模块         │                       │
│              └─────────────────────────┘                       │
└─────────────────────────────────────────────────────────────────┘
```

### 2.2 模块职责划分

#### 2.2.1 公共模块（nlink-core）

**职责**：封装所有跨平台通用的业务逻辑，以Go Module形式提供

**包含内容**：
- 连接管理、NAT探测、P2P引擎
- 流量调度、加密模块、设备管理
- 协议定义、存储接口、事件系统
- 平台抽象接口

#### 2.2.2 平台实现层

**职责**：实现平台抽象接口，提供平台专属功能

**Windows实现**：
- CLI框架：Cobra命令行框架
- 服务托管：Windows Service，开机自启，后台永久运行
- 权限管理：自动申请管理员权限
- 虚拟网卡：Wintun驱动（wintun.dll）
- Token认证：命令行传入Token，支持服务持久化配置

**Linux实现**：
- CLI框架：Cobra命令行框架
- 交互模式：支持交互式shell和一键命令
- 服务托管：systemd服务，守护进程
- 虚拟网卡：/dev/net/tun原生接口
- 路由配置：ip route命令

**Android实现**：
- UI框架：原生Android Jetpack Compose
- 服务托管：前台Service + VpnService
- 省电适配：忽略电池优化、后台白名单
- 虚拟网卡：VpnService.Builder

#### 2.2.2 核心内核层设计

**职责**：跨平台统一的业务逻辑，与平台无关

**模块划分**：
- 连接管理：WebSocket客户端、心跳保活、断线重连
- NAT探测：STUN协议、NAT类型识别
- P2P引擎：UDP/TCP打洞、连接协商、静默重试
- 流量调度：三级调度（局域网/P2P/中转）
- 加密模块：密钥协商、数据加密、完整性校验
- 设备管理：设备注册、IP管理、状态同步

#### 2.2.3 虚拟网卡层设计

**职责**：创建TUN设备，接管虚拟内网流量

**工作流程**：
```
1. 创建TUN设备（平台适配接口）
2. 配置IP地址和MTU
3. 注入系统路由（虚拟网段→TUN）
4. 启动读写协程
   - 读协程：从TUN读取→加密→发送
   - 写协程：接收→解密→写入TUN
5. 关闭时清理路由
```

#### 2.2.4 数据存储层设计

**职责**：本地配置、密钥、缓存的安全存储

**BadgerDB存储**：
- 设备密钥：Ed25519公私钥对（私钥加密存储）
- 本地配置：服务端地址、虚拟IP、设备别名
- 网络缓存：已知节点、NAT类型、连接历史
- 日志索引：本地日志文件索引

**内存缓存**：
- 在线设备列表：DeviceID → PeerInfo
- P2P会话状态：DeviceID → Session
- 路由表：VirtualIP → DeviceID

---

## 3. 核心模块详细设计（可直接照着编码）

### 3.1 连接管理模块设计

**核心目标**：维护与服务端的QUIC长连接，保障信令通道稳定

**连接状态机**：
```
Init → Connecting → Connected → Online
                ↓           ↓
           Reconnecting ←──┘
```

**心跳机制**：
- 周期：3秒固定间隔
- 超时：连续3次未响应（9秒）判定离线
- 心跳消息仅携带 timestamp，不携带设备信息
- 服务端仅更新缓存 LastSeen，不做数据库写操作
- 重连：指数退避策略，1s→2s→4s→8s→最大30s

**核心代码结构**：
```go
// nlink-core/connection/quic.go
type QUICClient struct {
    serverURL   string
    token       string
    deviceKey   string       // 设备唯一标识（Windows: BIOS UUID）
    deviceID    string       // 服务端返回的数据库自增ID
    deviceName  string       // 设备名称
    lanIP       string       // 局域网IP
    osType      int          // 操作系统类型
    virtualIP   string       // 分配的虚拟IP
    onReconnect func()       // 重连回调
    state       ConnState
    handlers    map[string][]MessageHandler
    mu          sync.RWMutex
}

func NewQUICClient(serverURL, token, deviceKey, deviceName, lanIP string, osType int) *QUICClient
func (c *QUICClient) Connect() error
func (c *QUICClient) Send(msg *Message) error
func (c *QUICClient) Close() error
func (c *QUICClient) RegisterHandler(msgType string, handler MessageHandler)
```

**Token传递方式**：
- 通过 QUIC 信令流发送 auth 消息，Token 作为 payload 的一个字段
- 消息格式：4字节大端序长度前缀 + JSON body

### 3.2 NAT探测模块设计

**核心目标**：识别本机NAT类型，为P2P打洞选择最佳策略

**探测流程**：
1. 向STUN服务器A发送绑定请求，获取公网IP1和端口1
2. 向STUN服务器B发送绑定请求，获取公网IP2和端口2
3. 对比结果判定NAT类型：
   - IP1==IP2 && Port1==Port2：锥形NAT
   - IP1==IP2 && Port1!=Port2：端口限制NAT
   - IP1!=IP2：对称NAT

**NAT类型与策略**：
| NAT类型 | 策略 | 预期成功率 |
|---------|------|-----------|
| 锥形NAT | UDP直接打洞 | >90% |
| 端口限制NAT | UDP+TCP双路 | ~70% |
| 对称NAT | TCP兜底 | ~40% |

### 3.3 P2P引擎模块设计

**核心目标**：建立端到端直连通道，最小化延迟

**打洞流程**：
1. A向服务端请求与B打洞
2. 服务端返回B的公网信息（IP、Port、NAT类型）
3. A同时向B的公网地址发送UDP探测包
4. B收到服务端通知后，向A发送UDP探测包
5. 双向穿透成功，建立直连

**超时处理**：
- UDP打洞超时：5秒，切换TCP打洞
- TCP打洞超时：10秒，触发中转降级
- 静默重试：30分钟后台自动重试

**核心代码结构**：
```go
// internal/kernel/p2p/engine.go
type P2PEngine struct {
    udpPuncher  *UDPPuncher
    tcpPuncher  *TCPPuncher
    sessions    map[string]*P2PSession
    mu          sync.RWMutex
}

func (e *P2PEngine) Punch(targetDeviceID string) (*P2PSession, error)
func (e *P2PEngine) Retry(targetDeviceID string)
```

### 3.4 虚拟网卡模块设计

**核心目标**：创建TUN设备，接管虚拟内网流量

**平台适配接口**：
```go
// internal/platform/interface/tun.go
type TUNInterface interface {
    Create(name string, ip net.IP, mtu int) error
    Close() error
    Read(buf []byte) (int, error)
    Write(buf []byte) (int, error)
}
```

**数据包处理流程**：
```
发送方向：
本地应用 → TUN设备 → 读取IP包 → 查路由表 → 加密 → 发送(P2P/中转)

接收方向：
网络接收 → 解密 → 查路由表 → 写入TUN → 本地应用
```

**路由管理**：
- 启动时注入：虚拟网段 → TUN设备
- 关闭时清理：删除注入的路由
- 路由冲突处理：优先使用TUN路由

### 3.5 流量调度模块设计

**核心目标**：智能选择最优传输路径

**三级调度策略**：

1. **一级：局域网直连**
   - 判定条件：同网段设备，ARP可达
   - 实现方式：本地ARP代理，直接二层通信
   - 优势：零延迟、零公网流量

2. **二级：P2P直连**
   - 判定条件：打洞成功，有活跃P2P会话
   - 实现方式：UDP/TCP直连，端到端加密
   - 优势：低延迟、不经过服务端

3. **三级：中转兜底**
   - 判定条件：P2P失败或不存在
   - 实现方式：服务端转发密文
   - 优势：保障通信不中断

**切换触发**：
- 检测到同网段设备：立即切换局域网直连
- P2P打洞成功：从中转切换P2P
- P2P连接断开：降级到中转
- 网络切换：重新判定路径

### 3.6 加密模块设计

**核心目标**：端到端加密，保障通信安全

**密钥体系**：
- 设备密钥：Ed25519公私钥对，设备注册时生成
- 会话密钥：X25519密钥交换，P2P连接时协商
- 数据加密：ChaCha20-Poly1305 AEAD加密

**密钥协商流程**：
```
A生成临时X25519密钥对 ──┐
                       ├──► 交换公钥 ──► 计算共享密钥
B生成临时X25519密钥对 ──┘
```

**数据加密**：
```
明文数据 + 序列号 + 时间戳
         ↓
    ChaCha20-Poly1305加密
         ↓
    密文 + 认证标签
```

### 3.7 设备管理模块设计

**核心目标**：设备注册、虚拟IP管理、状态同步

**设备注册流程（Token认证模式）**：
1. 客户端启动时通过命令行参数传入Token
2. 建立QUIC连接，打开信令流（首字节 0x01）
3. 通过信令流发送 auth 消息，携带以下字段：
   - `token`：认证令牌
   - `device_key`：设备唯一标识（Windows: BIOS UUID）
   - `device_name`：设备名称
   - `lan_ip`：局域网IP
   - `os_type`：操作系统类型
4. 服务端校验Token合法性，有效则返回 device_id 和 assigned_ip
5. 持久化存储到BadgerDB

**Token管理**：
- Token通过 `--token` 或 `-t` 参数传入
- Token可持久化到配置文件，避免重复输入
- Token包含设备身份信息和过期时间
- Token失效后需重新获取

**虚拟IP管理**：
- 支持用户自定义虚拟IP
- 本地校验网段合法性（10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16）
- 向服务端申请，冲突时调整或报错

**状态同步**：
- 上线时同步全量设备列表
- 实时接收设备上下线通知
- 维护本地在线设备缓存

---

## 4. 平台适配层详细设计

### 4.1 Windows平台

#### 4.1.1 Wintun驱动集成

```go
// internal/platform/windows/tun_windows.go

package windows

import (
    "net"
    "golang.zx2c4.com/wintun"
)

type WintunDevice struct {
    adapter wintun.Adapter
    session wintun.Session
    name    string
    ip      net.IP
    mtu     int
}

func (d *WintunDevice) Create(name string, ip net.IP, mtu int) error {
    // 加载wintun.dll
    adapter, err := wintun.CreateAdapter(name, "NLink", nil)
    if err != nil {
        return err
    }
    d.adapter = adapter
    
    // 配置IP地址
    // 使用netsh或WMI配置IP
    
    // 启动会话
    session, err := adapter.StartSession(0)
    if err != nil {
        return err
    }
    d.session = session
    
    return nil
}

func (d *WintunDevice) Read(buf []byte) (int, error) {
    return d.session.ReceivePacket(buf)
}

func (d *WintunDevice) Write(buf []byte) (int, error) {
    return d.session.SendPacket(buf)
}

func (d *WintunDevice) Close() error {
    d.session.End()
    d.adapter.Close()
    return nil
}
```

#### 4.1.2 Windows服务托管

```go
// internal/platform/windows/service_windows.go

package windows

import (
    "golang.org/x/sys/windows/svc"
)

type NLinkService struct {
    kernel *kernel.Kernel
}

func (s *NLinkService) Execute(args []string, r <-chan svc.ChangeRequest, changes chan<- svc.Status) (ssec bool, errno uint32) {
    const cmdsAccepted = svc.AcceptStop | svc.AcceptShutdown
    changes <- svc.Status{State: svc.StartPending}
    
    // 启动内核
    if err := s.kernel.Start(); err != nil {
        return true, 1
    }
    
    changes <- svc.Status{State: svc.Running, Accepts: cmdsAccepted}
    
    for {
        select {
        case c := <-r:
            switch c.Cmd {
            case svc.Interrogate:
                changes <- c.CurrentStatus
            case svc.Stop, svc.Shutdown:
                changes <- svc.Status{State: svc.StopPending}
                s.kernel.Stop()
                return false, 0
            }
        }
    }
}

func RunAsService() error {
    return svc.Run("NLink", &NLinkService{})
}
```

#### 4.1.3 Windows CLI设计

**设计原则**：纯CLI操作，无GUI，Token直接启动，与Linux客户端命令保持一致。

```go
// internal/platform/windows/cli/commands.go

package cli

import (
    "fmt"
    "github.com/spf13/cobra"
    "github.com/nlink/core/kernel"
    "github.com/nlink/core/config"
)

func NewRootCommand() *cobra.Command {
    root := &cobra.Command{
        Use:   "nlink.exe",
        Short: "NLink P2P Virtual Network Client for Windows",
        Long:  `NLink is a decentralized P2P virtual private network client. Pure CLI mode, no GUI.`,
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

// ========== 核心命令 ==========

func newStartCommand() *cobra.Command {
    var token string
    
    cmd := &cobra.Command{
        Use:   "start",
        Short: "Start NLink client (foreground mode)",
        Long:  `Start NLink client in foreground mode. Token is required via flag or config file.`,
        RunE: func(cmd *cobra.Command, args []string) error {
            // 优先使用命令行参数，其次读取配置文件
            if token == "" {
                cfg, err := config.Load()
                if err != nil {
                    return fmt.Errorf("token is required: use --token flag or run 'nlink.exe config set-token <TOKEN>' first")
                }
                token = cfg.Auth.Token
            }
            if token == "" {
                return fmt.Errorf("token is empty, use --token flag or config file")
            }
            
            k := kernel.New()
            k.SetToken(token)
            return k.Start()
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
            // 发送停止信号到运行中的进程
            return sendStopSignal()
        },
    }
}

func newStatusCommand() *cobra.Command {
    return &cobra.Command{
        Use:   "status",
        Short: "Show client status",
        RunE: func(cmd *cobra.Command, args []string) error {
            // 输出：连接状态、NAT类型、虚拟IP、在线设备数、隧道状态
            return showStatus()
        },
    }
}

// ========== 服务管理 ==========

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
                return installService()
            },
        },
        &cobra.Command{
            Use:   "uninstall",
            Short: "Uninstall Windows service",
            RunE: func(cmd *cobra.Command, args []string) error {
                return uninstallService()
            },
        },
        &cobra.Command{
            Use:   "start",
            Short: "Start Windows service",
            RunE: func(cmd *cobra.Command, args []string) error {
                return startService()
            },
        },
        &cobra.Command{
            Use:   "stop",
            Short: "Stop Windows service",
            RunE: func(cmd *cobra.Command, args []string) error {
                return stopService()
            },
        },
        &cobra.Command{
            Use:   "restart",
            Short: "Restart Windows service",
            RunE: func(cmd *cobra.Command, args []string) error {
                return restartService()
            },
        },
    )
    
    return serviceCmd
}

// ========== 配置管理 ==========

func newConfigCommand() *cobra.Command {
    configCmd := &cobra.Command{
        Use:   "config",
        Short: "Manage configuration",
    }
    
    // config set-token <TOKEN>
    configCmd.AddCommand(&cobra.Command{
        Use:   "set-token <TOKEN>",
        Short: "Set authentication token",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            return config.SetToken(args[0])
        },
    })
    
    // config set-server <URL>
    configCmd.AddCommand(&cobra.Command{
        Use:   "set-server <URL>",
        Short: "Set server signal URL (e.g. wss://signal.example.com:8080)",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            return config.SetServerURL(args[0])
        },
    })
    
    // config set-vip <IP>
    configCmd.AddCommand(&cobra.Command{
        Use:   "set-vip <IP>",
        Short: "Set virtual IP (e.g. 10.200.1.100)",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            return config.SetVirtualIP(args[0])
        },
    })
    
    // config set-alias <NAME>
    configCmd.AddCommand(&cobra.Command{
        Use:   "set-alias <NAME>",
        Short: "Set device alias name",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            return config.SetDeviceAlias(args[0])
        },
    })
    
    // config show
    configCmd.AddCommand(&cobra.Command{
        Use:   "show",
        Short: "Show current configuration",
        RunE: func(cmd *cobra.Command, args []string) error {
            return showConfig()
        },
    })
    
    return configCmd
}

// ========== 设备管理 ==========

func newDeviceCommand() *cobra.Command {
    deviceCmd := &cobra.Command{
        Use:   "devices",
        Short: "List online devices",
        RunE: func(cmd *cobra.Command, args []string) error {
            return listDevices()
        },
    }
    
    return deviceCmd
}

// ========== 端口转发 ==========

func newPortForwardCommand() *cobra.Command {
    pfCmd := &cobra.Command{
        Use:   "portforward",
        Short: "Manage port forward rules",
        Aliases: []string{"pf"},
    }
    
    // pf add --target <DEVICE_ID> --local <PORT> --remote <PORT> [--protocol tcp|udp]
    var targetID, protocol string
    var localPort, remotePort int
    addCmd := &cobra.Command{
        Use:   "add",
        Short: "Add port forward rule",
        RunE: func(cmd *cobra.Command, args []string) error {
            return addPortForwardRule(targetID, localPort, remotePort, protocol)
        },
    }
    addCmd.Flags().StringVar(&targetID, "target", "", "Target device ID (required)")
    addCmd.Flags().IntVar(&localPort, "local", 0, "Local port (required)")
    addCmd.Flags().IntVar(&remotePort, "remote", 0, "Remote port (required)")
    addCmd.Flags().StringVar(&protocol, "protocol", "tcp", "Protocol: tcp or udp")
    addCmd.MarkFlagRequired("target")
    addCmd.MarkFlagRequired("local")
    addCmd.MarkFlagRequired("remote")
    pfCmd.AddCommand(addCmd)
    
    // pf remove <RULE_ID>
    pfCmd.AddCommand(&cobra.Command{
        Use:   "remove <RULE_ID>",
        Short: "Remove port forward rule",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            return removePortForwardRule(args[0])
        },
    })
    
    // pf list
    pfCmd.AddCommand(&cobra.Command{
        Use:   "list",
        Short: "List all port forward rules",
        RunE: func(cmd *cobra.Command, args []string) error {
            return listPortForwardRules()
        },
    })
    
    // pf enable <RULE_ID>
    pfCmd.AddCommand(&cobra.Command{
        Use:   "enable <RULE_ID>",
        Short: "Enable port forward rule",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            return enablePortForwardRule(args[0])
        },
    })
    
    // pf disable <RULE_ID>
    pfCmd.AddCommand(&cobra.Command{
        Use:   "disable <RULE_ID>",
        Short: "Disable port forward rule",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            return disablePortForwardRule(args[0])
        },
    })
    
    return pfCmd
}

// ========== 日志 ==========

func newLogsCommand() *cobra.Command {
    var follow bool
    
    cmd := &cobra.Command{
        Use:   "logs",
        Short: "View client logs",
        RunE: func(cmd *cobra.Command, args []string) error {
            return showLogs(follow)
        },
    }
    
    cmd.Flags().BoolVarP(&follow, "follow", "f", false, "Follow log output in real-time")
    
    return cmd
}
```

**完整使用示例**：
```bash
# ========== Token配置 ==========
# 方式1: 命令行直接传入Token
nlink.exe start --token eyJhbGciOiJIUzI1NiIs...

# 方式2: 先配置Token到配置文件，再启动
nlink.exe config set-token eyJhbGciOiJIUzI1NiIs...
nlink.exe start

# 方式3: 配置文件完整配置
nlink.exe config set-server wss://signal.nlink.com:8080
nlink.exe config set-vip 10.200.1.100
nlink.exe config set-alias my-pc
nlink.exe config show              # 查看当前配置

# ========== 基本操作 ==========
nlink.exe start                    # 前台运行（使用配置文件中的Token）
nlink.exe start -t <TOKEN>         # 前台运行（命令行Token优先）
nlink.exe stop                     # 停止运行中的客户端
nnlink.exe status                  # 查看状态

# ========== Windows服务管理 ==========
nlink.exe service install          # 安装为Windows服务（开机自启）
nlink.exe service uninstall        # 卸载服务
nnlink.exe service start           # 启动服务
nnlink.exe service stop            # 停止服务
nnlink.exe service restart         # 重启服务

# ========== 设备查看 ==========
nlink.exe devices                  # 列出在线设备

# ========== 端口转发管理 ==========
nlink.exe pf add --target <DEVICE_ID> --local 3306 --remote 3306 --protocol tcp
nnlink.exe pf list                 # 列出所有规则
nnlink.exe pf enable <RULE_ID>     # 启用规则
nnlink.exe pf disable <RULE_ID>    # 禁用规则
nnlink.exe pf remove <RULE_ID>     # 删除规则

# ========== 日志 ==========
nlink.exe logs                     # 查看最近日志
nnlink.exe logs -f                 # 实时跟踪日志
```

### 4.2 Linux平台

#### 4.2.1 TUN设备操作

```go
// internal/platform/linux/tun_linux.go

package linux

import (
    "net"
    "os"
    "syscall"
    "unsafe"
)

type LinuxTUN struct {
    fd   int
    name string
    ip   net.IP
    mtu  int
}

func (t *LinuxTUN) Create(name string, ip net.IP, mtu int) error {
    // 打开TUN设备
    fd, err := syscall.Open("/dev/net/tun", syscall.O_RDWR, 0)
    if err != nil {
        return err
    }
    t.fd = fd
    
    // 配置TUN设备
    var ifr struct {
        name  [16]byte
        flags uint16
        _     [22]byte
    }
    copy(ifr.name[:], name)
    ifr.flags = syscall.IFF_TUN | syscall.IFF_NO_PI
    
    _, _, errno := syscall.Syscall(
        syscall.SYS_IOCTL,
        uintptr(fd),
        syscall.TUNSETIFF,
        uintptr(unsafe.Pointer(&ifr)),
    )
    if errno != 0 {
        return errno
    }
    
    t.name = name
    
    // 配置IP地址
    // 使用netlink或执行ip命令
    
    return nil
}

func (t *LinuxTUN) Read(buf []byte) (int, error) {
    return syscall.Read(t.fd, buf)
}

func (t *LinuxTUN) Write(buf []byte) (int, error) {
    return syscall.Write(t.fd, buf)
}

func (t *LinuxTUN) Close() error {
    return syscall.Close(t.fd)
}
```

#### 4.2.2 systemd服务集成

```ini
# resources/linux/nlink.service

[Unit]
Description=NLink P2P VPN Client
Documentation=https://nlink.example.com/docs
After=network-online.target
Wants=network-online.target

[Service]
Type=notify
ExecStart=/usr/local/bin/nlink-client
ExecReload=/bin/kill -HUP $MAINPID
Restart=on-failure
RestartSec=5s
KillMode=process

# 安全限制
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/nlink /var/log/nlink

# 资源限制
LimitNOFILE=65535
MemoryMax=200M
CPUQuota=50%

[Install]
WantedBy=multi-user.target
```

#### 4.2.3 CLI命令设计

```go
// internal/platform/linux/cli/commands.go

package cli

import (
    "github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
    root := &cobra.Command{
        Use:   "nlink",
        Short: "NLink P2P VPN Client",
        Long:  `NLink is a decentralized P2P virtual private network client.`,
    }
    
    root.AddCommand(
        newStartCommand(),
        newStopCommand(),
        newStatusCommand(),
        newConfigCommand(),
        newDeviceCommand(),
    )
    
    return root
}

func newStartCommand() *cobra.Command {
    return &cobra.Command{
        Use:   "start",
        Short: "Start NLink service",
        RunE: func(cmd *cobra.Command, args []string) error {
            kernel := kernel.New()
            return kernel.Start()
        },
    }
}

func newStatusCommand() *cobra.Command {
    return &cobra.Command{
        Use:   "status",
        Short: "Show NLink status",
        RunE: func(cmd *cobra.Command, args []string) error {
            // 查询状态并显示
            return nil
        },
    }
}
```

### 4.3 Android平台

#### 4.3.1 VpnService集成

```go
// internal/platform/android/tun_android.go

package android

import (
    "net"
    "golang.org/x/mobile/app"
)

type AndroidVPN struct {
    service vpn.Service
    iface   *vpn.Interface
}

func (v *AndroidVPN) Create(ip net.IP, mtu int) error {
    builder := v.service.Builder()
    
    // 配置虚拟网卡
    builder.SetSession("NLink")
    builder.SetMtu(mtu)
    builder.AddAddress(ip.String(), 24)
    builder.AddRoute("10.200.0.0", 16)
    
    // 建立VPN连接
    iface, err := builder.Establish()
    if err != nil {
        return err
    }
    
    v.iface = iface
    return nil
}

func (v *AndroidVPN) Read(buf []byte) (int, error) {
    return v.iface.Read(buf)
}

func (v *AndroidVPN) Write(buf []byte) (int, error) {
    return v.iface.Write(buf)
}

func (v *AndroidVPN) Close() error {
    return v.iface.Close()
}
```

#### 4.3.2 省电策略适配

```go
// internal/platform/android/sys/power.go

package sys

import (
    "android/app"
    "android/os"
    "android/net"
)

func RequestIgnoreBatteryOptimization(activity app.Activity) {
    // 引导用户设置忽略电池优化
    intent := app.NewIntent("android.settings.REQUEST_IGNORE_BATTERY_OPTIMIZATIONS")
    intent.SetData("package:" + activity.GetPackageName())
    activity.StartActivity(intent)
}

func AcquireWakeLock(service app.Service) {
    powerManager := service.GetSystemService("power").(os.PowerManager)
    wakeLock := powerManager.NewWakeLock(
        os.PARTIAL_WAKE_LOCK,
        "NLink::P2PConnection",
    )
    wakeLock.Acquire()
}
```

### 4.4 Web/H5平台

#### 4.4.1 平台定位

Web/H5端与原生客户端本质不同，不创建虚拟网卡、不执行P2P打洞、不接管系统流量。定位为**纯管理后台**，功能仅限：

1. 用户注册、登录
2. 查看设备列表
3. 配置端口转发规则
4. 个人中心管理

所有配置操作通过HTTP请求发送至服务端，服务端保存后通过WebSocket推送给对应设备客户端执行。

#### 4.4.2 技术栈

| 模块 | 方案 | 版本 | 说明 |
|------|------|------|------|
| 前端框架 | Vue 3 | 3.4+ | Composition API |
| 构建工具 | Vite | 6.x | 开发体验好 |
| CSS框架 | Tailwind CSS | 4.x | 原子化CSS，响应式适配 |
| HTTP请求 | Axios | 1.x | 请求拦截、Token注入 |
| 状态管理 | Pinia | 2.x | Vue3官方推荐 |
| 路由 | Vue Router | 4.x | 登录守卫 |
| 本地存储 | Dexie.js | 4.x | IndexedDB封装 |
| 图标 | Material Symbols Outlined | - | Google Fonts CDN引入 |
| 字体 | Inter + Work Sans | - | Google Fonts CDN引入 |
| 语言 | JavaScript (ES6+) | - | 不使用TypeScript |

#### 4.4.3 项目结构

```
nlink-web/
├── public/
│   └── index.html
├── src/
│   ├── api/
│   │   ├── request.js              # axios封装，Token注入、错误拦截
│   │   ├── auth.js                 # 登录、注册、刷新Token
│   │   ├── device.js              # 设备列表CRUD
│   │   ├── mesh.js                # 组网管理（添加/移除设备、分配虚拟IP）
│   │   └── portForward.js         # 端口转发CRUD
│   ├── views/
│   │   ├── Login.vue               # 登录页
│   │   ├── Register.vue            # 注册页
│   │   ├── Dashboard.vue           # 主面板
│   │   ├── DeviceList.vue          # 设备列表页
│   │   ├── MeshNetwork.vue         # 组网管理页
│   │   ├── PortForward.vue         # 端口转发配置页
│   │   └── Profile.vue             # 个人中心
│   ├── components/
│   │   ├── DeviceCard.vue          # 设备卡片
│   │   ├── MeshDeviceCard.vue      # 组网设备卡片（含虚拟IP）
│   │   ├── AddToMeshDialog.vue     # 添加设备到组网弹窗
│   │   └── PortForwardDialog.vue   # 添加/编辑端口转发弹窗
│   ├── stores/
│   │   └── user.js                 # 用户状态（Token、用户信息）
│   ├── router/
│   │   └── index.js                # 路由，登录守卫
│   ├── index.css                   # Tailwind CSS 入口
│   ├── App.vue
│   └── main.js
├── package.json
└── vite.config.js                  # Vite + Tailwind CSS 插件配置
```

#### 4.4.4 API接口定义

**设备列表相关**：

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/auth/register` | POST | 邮箱注册 |
| `/api/auth/login` | POST | 登录，返回Token |
| `/api/auth/refresh` | POST | 刷新Token |
| `/api/devices` | GET | 获取当前用户设备列表（所有已登录设备） |
| `/api/devices/:id` | GET | 获取单个设备详情 |
| `/api/devices/:id` | DELETE | 删除设备（从用户账号中移除） |

**组网管理相关**：

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/mesh/devices` | GET | 获取组网内设备列表（含虚拟IP） |
| `/api/mesh/devices` | POST | 将设备添加到组网（需指定device_id和virtual_ip） |
| `/api/mesh/devices/:id` | DELETE | 将设备从组网移除（释放虚拟IP） |
| `/api/mesh/devices/:id` | PATCH | 修改设备虚拟IP |

**端口转发相关**：

| 接口 | 方法 | 说明 |
|------|------|------|
| `/api/devices/:id/port-forwards` | GET | 获取设备的端口转发规则列表 |
| `/api/devices/:id/port-forwards` | POST | 添加端口转发规则 |
| `/api/devices/:id/port-forwards/:fid` | PUT | 修改端口转发规则 |
| `/api/devices/:id/port-forwards/:fid` | DELETE | 删除端口转发规则 |
| `/api/devices/:id/port-forwards/:fid` | PATCH | 启用/禁用端口转发 |

所有请求Header携带 `Authorization: Bearer <token>`。

#### 4.4.5 数据模型

```sql
-- 设备列表（已登录设备，自动出现）
CREATE TABLE devices (
    device_id   VARCHAR(36) PRIMARY KEY,
    user_id     VARCHAR(36) NOT NULL,
    device_name VARCHAR(64) NOT NULL,
    group_name  VARCHAR(32) DEFAULT '默认分组',
    lan_ip      VARCHAR(45) COMMENT '设备内网IP',
    public_ip   VARCHAR(45) COMMENT '设备公网IP',
    nat_type    VARCHAR(32) COMMENT 'NAT类型',
    status      ENUM('online','offline') DEFAULT 'offline',
    last_seen   DATETIME,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);

-- 组网设备（用户手动添加到组网的设备）
CREATE TABLE mesh_devices (
    id          VARCHAR(36) PRIMARY KEY,
    device_id   VARCHAR(36) NOT NULL UNIQUE,
    user_id     VARCHAR(36) NOT NULL,
    virtual_ip  VARCHAR(45) NOT NULL COMMENT '组网虚拟IP',
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    INDEX idx_user_id (user_id),
    INDEX idx_device_id (device_id),
    UNIQUE INDEX idx_virtual_ip (user_id, virtual_ip),
    FOREIGN KEY (device_id) REFERENCES devices(device_id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);

-- 端口转发规则（为设备列表中的设备配置）
CREATE TABLE port_forward_rules (
    id          VARCHAR(36) PRIMARY KEY,
    device_id   VARCHAR(36) NOT NULL,
    name        VARCHAR(64) NOT NULL COMMENT '规则名称，如SSH、Web服务',
    protocol    ENUM('tcp','udp') NOT NULL DEFAULT 'tcp',
    port        INT NOT NULL COMMENT '对外暴露端口',
    target_port INT NOT NULL COMMENT '转发目标端口',
    target_ip   VARCHAR(45) DEFAULT NULL COMMENT '目标IP，为空则转发本机',
    enabled     TINYINT(1) NOT NULL DEFAULT 1,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_device_id (device_id),
    FOREIGN KEY (device_id) REFERENCES devices(device_id) ON DELETE CASCADE
);
```

#### 4.4.6 H5适配方案

**布局适配**：
- 使用 Tailwind CSS 原子化工具类实现响应式布局
- 容器使用 `max-w-md mx-auto` 限制最大宽度并居中
- 开发时直接使用 Tailwind 工具类（如 `px-4 py-2 text-sm`）

**Tailwind CSS 配置**：
```js
// vite.config.js
import tailwindcss from '@tailwindcss/vite'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
})
```
```css
/* index.css */
@import "tailwindcss";

@theme {
  --font-sans: "Inter", ui-sans-serif, system-ui, sans-serif;
  --font-mono: "Work Sans", ui-monospace, SFMono-Regular, monospace;
  --color-primary: #005cae;
  --color-primary-container: #0074da;
  --color-secondary: #006d33;
  --color-surface: #faf9fa;
  --color-outline: #717785;
  --color-error: #ba1a1a;
}
```

**浏览器兼容**：

| 浏览器 | 兼容方案 |
|--------|----------|
| iOS Safari | CSS `env(safe-area-inset-bottom)` 适配刘海屏/底部横条 |
| Android Chrome | 原生支持，无需特殊处理 |
| 微信内置浏览器 | 标准触摸事件 + active 状态反馈 |
| 支付宝内置浏览器 | 同微信方案 |

**存储方案**：
```js
// stores/db.js
import Dexie from 'dexie'

const db = new Dexie('nlink')
db.version(1).stores({
  auth: 'key, value',       // token、email等
  devices: 'device_id',     // 设备列表缓存
  config: 'key, value'      // 用户配置
})

export default db
```

#### 4.4.7 与服务端交互流程

**流程一：设备上线（自动进入设备列表）**
```
┌──────────────┐         ┌──────────────┐
│   设备客户端  │         │    服务端     │
│    (Go)      │         │    (Go)      │
└──────┬───────┘         └──────┬───────┘
       │                        │
       │  ① 携带Token连接       │
       │───────────────────────►│
       │                        │  ② 验证Token
       │                        │  ③ 生成DeviceID
       │                        │  ④ 存入devices表
       │  ⑤ 返回DeviceID+配置   │
       │◄───────────────────────│
       │                        │
       │  ⑥ 心跳保活(3s间隔)    │
       │───────────────────────►│
```

**流程二：Web端管理设备列表、组网、端口转发**
```
┌──────────────┐         ┌──────────────┐         ┌──────────────┐
│   Web端      │         │    服务端     │         │   设备客户端  │
│  (浏览器)    │         │    (Go)      │         │    (Go)      │
└──────┬───────┘         └──────┬───────┘         └──────┬───────┘
       │                        │                        │
       │  ① GET /devices        │                        │
       │───────────────────────►│                        │
       │◄───────────────────────│                        │
       │  返回设备列表（全部已登录设备）│                   │
       │                        │                        │
       │  ② POST /mesh/devices  │                        │
       │  (device_id + virtual_ip)│                       │
       │───────────────────────►│                        │
       │                        │  ③ 存入mesh_devices表  │
       │                        │                        │
       │                        │  ④ WebSocket推送组网变更│
       │                        │───────────────────────►│
       │                        │                        │  ⑤ 更新本地路由表
       │                        │                        │
       │  ⑥ POST port-forwards  │                        │
       │───────────────────────►│                        │
       │                        │  ⑦ 存入MySQL           │
       │                        │                        │
       │                        │  ⑧ WebSocket推送转发变更│
       │                        │───────────────────────►│
       │                        │                        │  ⑨ 执行iptables/netsh
```

**流程三：组网内设备通过虚拟IP互访**
```
┌──────────────┐         ┌──────────────┐
│  设备A       │         │  设备C       │
│ 10.10.0.1    │         │ 10.10.0.2    │
└──────┬───────┘         └──────┬───────┘
       │                        │
       │  应用访问 10.10.0.2:80  │
       │                        │
       │  TUN网卡截获流量        │
       │                        │
       │  路由判定：             │
       │  同网段→内网直连        │
       │  跨网段→P2P打洞/中转    │
       │                        │
       │◄═══════════════════════►│
       │    加密通道传输         │
```

#### 4.4.8 客户端执行端口转发

客户端收到服务端推送的端口转发配置变更后，在本地执行端口转发：

| 平台 | 实现方式 | 示例 |
|------|---------|------|
| Linux | iptables | `iptables -t nat -A PREROUTING -p tcp --dport 2222 -j REDIRECT --to-port 22` |
| Windows | netsh portproxy | `netsh interface portproxy add v4tov4 listenport=2222 connectport=22` |

---

## 5. 数据层详细设计（BadgerDB + 内存缓存）

### 5.1 BadgerDB存储设计

**数据库路径**：
- Windows: `%LOCALAPPDATA%\NLink\data\`
- Linux: `/var/lib/nlink/`
- Android: `/data/data/com.nlink.app/files/`

**Key前缀设计**：
```
device:     设备相关数据
config:     配置数据
network:    网络缓存
crypto:     加密密钥
log:        日志索引
```

**核心数据表**：

| Key | Value | 说明 |
|-----|-------|------|
| device:id | string | DeviceID |
| device:private_key | []byte(encrypted) | Ed25519私钥 |
| device:public_key | []byte | Ed25519公钥 |
| device:alias | string | 设备别名 |
| config:server_url | string | 服务端地址 |
| config:virtual_ip | string | 虚拟IP |
| config:auto_start | bool | 开机自启 |
| network:nat_type | string | NAT类型 |
| network:peers | []byte(json) | 已知节点列表 |

### 5.2 内存缓存设计

```go
// internal/storage/cache/device_cache.go

type DeviceCache struct {
    onlineDevices map[string]*PeerInfo
    routeTable    map[string]string  // VirtualIP -> DeviceID
    p2pSessions   map[string]*P2PSession
    mu            sync.RWMutex
}

type PeerInfo struct {
    DeviceID   string
    VirtualIP  net.IP
    PublicIP   net.IP
    PublicPort int
    NATType    string
    LastSeen   time.Time
    IsDirect   bool
    Latency    time.Duration
}

func (c *DeviceCache) AddDevice(info *PeerInfo)
func (c *DeviceCache) RemoveDevice(deviceID string)
func (c *DeviceCache) GetDevice(deviceID string) *PeerInfo
func (c *DeviceCache) GetDeviceByIP(ip string) *PeerInfo
```

---

## 6. 核心流程时序图

### 6.1 客户端启动流程

```
User/UI         Client              Kernel              Server
  │               │                   │                   │
  │──启动────────►│                   │                   │
  │               │                   │                   │
  │               │──加载配置────────►│                   │
  │               │◄──配置────────────│                   │
  │               │                   │                   │
  │               │──初始化内核──────►│                   │
  │               │                   │                   │
  │               │                   │──获取设备标识────►│
  │               │                   │  (BIOS UUID)      │
  │               │                   │                   │
  │               │                   │──连接QUIC────────►│
  │               │                   │◄──连接成功────────│
  │               │                   │                   │
  │               │                   │──打开信令流──────►│
  │               │                   │  (首字节 0x01)    │
  │               │                   │                   │
  │               │                   │──发送auth────────►│
  │               │                   │  {token, device_key,│
  │               │                   │   device_name,    │
  │               │                   │   lan_ip, os_type}│
  │               │                   │◄──返回device_id   │
  │               │                   │    + assigned_ip  │
  │               │                   │                   │
  │               │                   │──创建TUN────────►│
  │               │                   │◄──网卡就绪────────│
  │               │                   │                   │
  │               │                   │──配置路由───────►│
  │               │                   │◄──路由配置完成────│
  │               │                   │                   │
  │               │                   │──启动心跳────────►│
  │               │                   │  (每3秒, timestamp)│
  │               │                   │                   │
  │               │◄──启动完成────────│                   │
  │◄──显示状态────│                   │                   │
```

### 6.2 跨设备通信流程

```
AppA            ClientA             ClientB                 AppB
  │               │                   │                       │
  │──发送数据────►│                   │                       │
  │               │                   │                       │
  │               │──TUN读取────────►│                       │
  │               │                   │                       │
  │               │──路由判定───────►│                       │
  │               │◄──路径类型────────│                       │
  │               │                   │                       │
  │               │──发送数据───────►│                       │
  │               │  (P2P/中转)       │                       │
  │               │                   │                       │
  │               │                   │──接收数据────────────►│
  │               │                   │   (解密)              │
  │               │                   │                       │
  │               │                   │──写入TUN────────────►│
  │               │                   │                       │
  │               │                   │                       │──应用接收
```

### 6.3 网络切换恢复流程

```
Client                          Server
  │                               │
  │──网络断开检测────────────────►│
  │                               │
  │──标记P2P连接断开──────────────│
  │                               │
  │──指数退避重连────────────────►│
  │                               │
  │◄──新网络连接成功──────────────│
  │                               │
  │──重新注册设备───────────────►│
  │◄──恢复在线状态────────────────│
  │                               │
  │──后台静默重试P2P─────────────│
  │                               │
  │◄──恢复通信────────────────────│
```

---

## 7. 性能与资源设计

### 7.1 性能指标

| 指标 | 目标值 | 测试方法 |
|------|--------|----------|
| 启动时间 | ≤3秒 | 端到端计时 |
| 首次连接 | ≤5秒 | 注册+网卡创建 |
| NAT探测 | ≤2秒 | 单设备测试 |
| P2P打洞 | ≤5秒 | 双设备测试 |
| 网络切换恢复 | ≤3秒 | 断网重连测试 |
| 内存占用 | ≤100MB | 资源监控 |
| CPU占用 | ≤5% | 空闲状态 |

### 7.2 资源优化策略

| 优化点 | 策略 |
|--------|------|
| 内存 | 对象池复用、及时释放、流式处理 |
| CPU | 异步IO、批量处理、避免忙等待 |
| 网络 | 连接复用、压缩传输、智能路由 |
| 电量 | 心跳合并、批量处理、后台降频 |

---

## 8. 异常处理与自愈

### 8.1 故障场景与应对

| 故障场景 | 影响 | 自愈策略 | 恢复时间 |
|----------|------|----------|---------|
| 服务端断开 | 无法注册/心跳 | 指数退避重连 | <30s |
| P2P连接断开 | 流量走中转 | 后台静默重试 | <30min |
| TUN网卡异常 | 流量不通 | 重建网卡 | <5s |
| 网络切换 | 连接中断 | 自动重连 | <3s |
| 配置损坏 | 启动失败 | 恢复默认配置 | <1s |

### 8.2 异常处理流程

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

## 9. 安全设计

### 9.1 安全措施清单

| 安全层面 | 措施 | 实现方式 |
|----------|------|----------|
| 本地存储 | 加密存储 | BadgerDB+AES-256-GCM |
| 密钥保护 | 私钥不出库 | 内存中使用，不落盘明文 |
| 通信加密 | 端到端加密 | ChaCha20-Poly1305 |
| 身份认证 | Token认证 | JWT Token + Ed25519签名验证 |
| 防重放攻击 | 时间戳+nonce | 消息唯一性校验 |

### 9.2 密钥安全

```
设备私钥 (Ed25519)
       │
       ▼
┌─────────────────────────────────────────────┐
│ 生成时: 内存中生成                          │
│                                             │
│ 存储时: AES-256-GCM加密                     │
│         ↓                                   │
│         加密密钥派生自:                     │
│         - 设备硬件信息                      │
│         - 随机盐值                          │
│                                             │
│ 使用时: 解密后驻留内存                      │
│         程序退出自动清理                    │
└─────────────────────────────────────────────┘
```

---

## 10. 部署与安装设计

### 10.1 Windows安装

**系统要求**：
- Windows 10 / Windows 11 / Windows Server 2016+
- 管理员权限（安装Wintun驱动和注册服务时需要）

**安装包结构**：
```
nlink-client-windows-amd64/
├── nlink.exe                 # 主程序（CLI）
├── wintun-amd64.dll          # Wintun驱动(x64)
├── wintun-arm64.dll          # Wintun驱动(ARM64)
├── config.yaml               # 默认配置文件
└── install.bat               # 可选：一键安装脚本
```

**安装流程**：
```bash
# 1. 解压到安装目录
mkdir "C:\Program Files\NLink"
copy nlink.exe wintun-*.dll config.yaml "C:\Program Files\NLink\"
cd "C:\Program Files\NLink"

# 2. 配置Token（二选一）
# 方式A: 命令行配置
nlink.exe config set-token eyJhbGciOiJIUzI1NiIs...
# 方式B: 直接编辑config.yaml
# auth:
#   token: "eyJhbGciOiJIUzI1NiIs..."

# 3. 配置服务端地址（可选，默认使用配置文件中的地址）
nlink.exe config set-server wss://signal.nlink.com:8080

# 4. 配置设备别名（可选）
nlink.exe config set-alias my-pc

# 5. 注册Windows服务（开机自启）
nlink.exe service install

# 6. 启动服务
nlink.exe service start
```

**使用方式**：
```bash
# 方式一：后台服务模式（推荐生产环境）
nlink.exe service install     # 安装服务
nnlink.exe service start      # 启动服务
nnlink.exe status             # 查看状态
nnlink.exe logs               # 查看日志
nnlink.exe service stop       # 停止服务
nnlink.exe service uninstall  # 卸载服务

# 方式二：前台运行模式（推荐调试环境）
nlink.exe start --token eyJhbGciOiJIUzI1NiIs...
# 或
nnlink.exe start              # 使用config.yaml中的Token
# Ctrl+C 停止
```

**配置文件 config.yaml**：
```yaml
client:
  device_alias: "my-pc"       # 设备别名
  auto_start: true             # 开机自启

server:
  signal_url: "wss://signal.nlink.com:8080"  # 服务端地址
  reconnect_interval: 1        # 重连初始间隔(秒)
  max_reconnect_interval: 30   # 重连最大间隔(秒)

auth:
  token: "eyJhbGciOiJIUzI1NiIs..."  # 认证Token

network:
  virtual_ip: "10.200.1.100"   # 虚拟IP（可选，留空自动分配）
  subnet: "10.200.0.0/16"     # 虚拟网段
  mtu: 1400                    # MTU

p2p:
  enable_udp: true             # 启用UDP打洞
  enable_tcp: true             # 启用TCP打洞
  punch_timeout: 10            # 打洞超时(秒)
  retry_interval: 1800         # 静默重试间隔(秒)

crypto:
  key_rotation_interval: 3600  # 密钥轮转间隔(秒)

log:
  level: "info"                # 日志级别
  max_size: 100                # 单文件最大MB
  max_backups: 3               # 保留备份数
  max_age: 30                  # 保留天数
```

**卸载流程**：
```bash
# 1. 停止并卸载服务
nlink.exe service stop
nlink.exe service uninstall

# 2. 删除安装目录
rmdir /s /q "C:\Program Files\NLink"

# 3. 删除本地数据（可选）
rmdir /s /q "%LOCALAPPDATA%\NLink"
```

### 10.2 Linux安装

**安装方式**：
```bash
# 下载安装脚本
curl -fsSL https://nlink.example.com/install.sh | sudo bash

# 或手动安装
sudo dpkg -i nlink-client_amd64.deb
# 或
sudo rpm -i nlink-client_amd64.rpm
```

**安装流程**：
1. 复制二进制文件到/usr/local/bin/
2. 创建配置目录/etc/nlink/
3. 安装systemd服务
4. 创建数据目录/var/lib/nlink/
5. 启动服务

### 10.3 Android安装

**APK安装**：
1. 下载APK文件
2. 安装应用
3. 授权VpnService
4. 配置服务端地址
5. 启动连接

---

## 11. 上线验收清单

| 序号 | 验收项 | 验收标准 | 状态 |
|------|--------|----------|------|
| 1 | 跨平台编译 | Windows/Linux/Android均可编译 | ☐ |
| 2 | Windows安装 | 解压即用，Wintun驱动静默安装成功 | ☐ |
| 3 | Windows CLI基础命令 | start/stop/status/logs 命令正常 | ☐ |
| 4 | Windows Token配置 | config set-token / --token 参数均正常 | ☐ |
| 5 | Windows Service管理 | service install/uninstall/start/stop/restart 正常 | ☐ |
| 6 | Windows开机自启 | 注册服务后重启系统，服务自动启动 | ☐ |
| 7 | Windows端口转发CLI | pf add/remove/list/enable/disable 正常 | ☐ |
| 8 | Linux安装 | systemd服务正常，命令行可用 | ☐ |
| 9 | Android安装 | APK安装正常，VpnService授权 | ☐ |
| 10 | 设备注册 | 首次启动正常注册获取DeviceID | ☐ |
| 11 | 虚拟IP配置 | 自定义IP/自动分配均正常 | ☐ |
| 12 | TUN网卡创建 | 三端均能创建并配置网卡 | ☐ |
| 13 | NAT探测 | 准确识别NAT类型 | ☐ |
| 14 | P2P打洞 | 锥形NAT成功率>90% | ☐ |
| 15 | 流量调度 | 三级调度自动切换正常 | ☐ |
| 16 | 加密通信 | 端到端加密有效 | ☐ |
| 17 | 心跳保活 | 3秒心跳，断线自动重连 | ☐ |
| 18 | 网络切换 | WiFi/有线切换无感恢复 | ☐ |
| 19 | 后台常驻 | 7×24小时稳定运行 | ☐ |
| 20 | 资源占用 | 内存≤100MB，CPU≤5% | ☐ |
| 21 | 本地存储 | BadgerDB加密存储正常 | ☐ |
| 22 | 端口转发组网 | 设备间端口转发P2P直连正常 | ☐ |
| 23 | 端口转发中转降级 | P2P失败自动降级中转，应用无感知 | ☐ |
| 24 | Web登录注册 | 邮箱注册、登录、Token获取正常 | ☐ |
| 25 | Web设备列表 | 设备列表展示、在线状态正确 | ☐ |
| 26 | Web组网管理 | 从设备列表添加/移除设备、分配/修改虚拟IP正常 | ☐ |
| 27 | Web端口转发 | 端口转发规则增删改查、启禁用正常 | ☐ |
| 28 | 组网虚拟IP互访 | 组网内设备通过虚拟IP可互访任意端口 | ☐ |
| 29 | Web H5兼容 | iOS Safari / Android Chrome / 微信浏览器正常 | ☐ |
| 30 | Web响应式 | 375px~1920px全尺寸布局正常 | ☐ |

---

## 12. 附录

### 12.1 消息协议格式

**信令消息格式（QUIC信令流）：**

采用 4 字节大端序长度前缀 + JSON Body 的格式：

```
+--------+------------------+
| Length  | JSON Body        |
| (4byte) | (Length bytes)   |
+--------+------------------+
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
| github.com/quic-go/quic-go | v0.40+ | QUIC协议（信令通道） |
| dgraph-io/badger/v4 | v4.0+ | 本地存储 |
| golang.org/x/crypto | latest | 加密算法 |
| **Web/H5前端** | | |
| vue | 3.4+ | 前端框架 |
| tailwindcss | 4.x | 原子化CSS框架 |
| axios | 1.x | HTTP请求库 |
| pinia | 2.x | 状态管理 |
| vue-router | 4.x | 前端路由 |
| dexie | 4.x | IndexedDB封装 |
| github.com/songgao/water | latest | TUN设备(跨平台) |
| golang.zx2c4.com/wintun | latest | Windows TUN |
| go.uber.org/zap | v1.24+ | 日志组件 |
| fyne.io/fyne/v2 | v2.4+ | Windows GUI |
| github.com/spf13/cobra | v1.7+ | Linux CLI |
| golang.org/x/mobile | latest | Android支持 |

---

**文档版本**：V1.0  
**最后更新**：2026-05-06  
**文档状态**：已审核，可进入开发阶段
