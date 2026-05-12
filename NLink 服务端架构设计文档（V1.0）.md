# NLink 服务端架构设计文档（V1.0）

**文档类型**：服务端整体架构设计  
**项目名称**：NLink 去中心化P2P虚拟内网组网系统  
**运行环境**：云服务器 / Linux + Docker + MySQL  
**开发语言**：Golang 1.21+  
**架构模式**：四层分层架构 + Worker Pool 并发管控 + 无状态可集群扩容  

---

## 一、整体架构总览

### 1.1 架构全景图

```
┌─────────────────────────────────────────────────────────────────────┐
│                        NLink Server Architecture                    │
├─────────────────────────────────────────────────────────────────────┤
│                                                                     │
┌─────────────────────────────────────────────────────────────┐   │
│                    网络接入层 (Network Layer)               │   │
│  ┌──────────────────────────────────────────────────────┐   │   │
│  │              QUIC Server (quic-go)                   │   │   │
│  │              端口: :8080 (UDP)                        │   │   │
│  │                                                      │   │   │
│  │  ┌─────────────┐ ┌─────────────┐ ┌───────────────┐  │   │   │
│  │  │ 信令流      │ │ 中转流      │ │ 端口转发流    │  │   │   │
│  │  │ (双向流)    │ │ (可靠流)    │ │ (P2P数据)    │  │   │   │
│  │  └─────────────┘ └─────────────┘ └───────────────┘  │   │   │
│  │                                                      │   │   │
│  │  优势: 1个端口 | 内置TLS 1.3 | 0-RTT | 多路复用     │   │   │
│  └──────────────────────────────────────────────────────┘   │   │
│                           │                                  │   │
│  ┌────────────────────────┴───────────────────────────────┐ │   │
│  │  Token校验 │ 报文校验 │ 加密签名 │ 恶意拦截            │ │   │
│  └────────────────────────────────────────────────────────┘ │   │
└─────────────────────────────────────────────────────────────┘   │
│                              │                                      │
│                              ▼                                      │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                  并发调度层 (Worker Pool)                   │   │
│  │  ┌───────────────────────────────────────────────────────┐  │   │
│  │  │              Task Queue (容量: 1000-2000)             │  │   │
│  │  └──────────────────────────┬────────────────────────────┘  │   │
│  │  ┌──────────┬──────────┬──────────┬──────────┬──────────┐  │   │
│  │  │ Worker 1 │ Worker 2 │ Worker 3 │  ...     │ Worker N │  │   │
│  │  │ (20-50)  │          │          │          │          │  │   │
│  │  └──────────┴──────────┴──────────┴──────────┴──────────┘  │   │
│  │                                                             │   │
│  │  功能: 限流削峰 │ 任务排队 │ 超时丢弃 │ 异常隔离 │ 监控    │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                              │                                      │
│                              ▼                                      │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                    核心业务层 (Business Layer)              │   │
│  │                                                             │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌──────────────────┐   │   │
│  │  │ 用户管理    │  │ 设备管理    │  │ IP管控           │   │   │
│  │  │ UserMgr     │  │ DeviceMgr   │  │ IPManager        │   │   │
│  │  └─────────────┘  └─────────────┘  └──────────────────┘   │   │
│  │                                                             │   │
│  │  ┌─────────────┐  ┌─────────────┐  ┌──────────────────┐   │   │
│  │  │ NAT探测     │  │ P2P信令     │  │ 中转服务         │   │   │
│  │  │ NATDetector │  │ P2PSignaler │  │ RelayService     │   │   │
│  │  └─────────────┘  └─────────────┘  └──────────────────┘   │   │
│  │                                                             │   │
│  │  ┌─────────────┐  ┌─────────────┐                         │   │
│  │  │ 心跳同步    │  │ 日志统计    │                         │   │
│  │  │ Heartbeat   │  │ Logger      │                         │   │
│  │  └─────────────┘  └─────────────┘                         │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                              │                                      │
│                              ▼                                      │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │                    数据持久层 (Data Layer)                  │   │
│  │  ┌─────────────────────────┐  ┌────────────────────────┐   │   │
│  │  │  sync.Map 内存缓存      │  │  MySQL 数据库          │   │   │
│  │  │  - 在线设备状态         │  │  - 用户表              │   │   │
│  │  │  - 打洞会话             │  │  - Token表             │   │   │
│  │  │  - 心跳临时数据         │  │  - 设备表              │   │   │
│  │  │  - NAT类型              │  │  - IP分配表            │   │   │
│  │  └─────────────────────────┘  └────────────────────────┘   │   │
│  │                                                             │   │
│  │  同步策略: 写库成功 → 更新缓存 │ 删数据 → 清理缓存         │   │
│  │  启动预热: 从MySQL拉取全量数据 → 重建内存缓存              │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
└─────────────────────────────────────────────────────────────────────┘
```

### 1.2 架构设计原则

| 原则 | 说明 | 落地方式 |
|------|------|----------|
| **低资源优先** | 适配云服务器环境 | 内存占用≤512MB，CPU使用率可控 |
| **限流防崩** | 防止并发洪峰打垮服务 | Worker Pool全局管控，队列满即拒绝 |
| **数据强一致** | 用户、IP、设备台账零冲突 | MySQL唯一索引 + 代码层双重校验 |
| **自愈容错** | 断库、断网、容器重启自动恢复 | 重试机制、缓存兜底、预热重建 |
| **无状态扩展** | 支持集群横向扩容 | 业务数据全归MySQL，节点无状态 |

---

## 二、项目目录结构

```
nlink-server/
├── cmd/                          # 入口程序
│   └── server/
│       └── main.go               # 服务启动入口
│
├── internal/                     # 内部核心代码（不对外暴露）
│   ├── config/                   # 配置管理
│   │   ├── config.go             # 配置加载与解析
│   │   └── default.go            # 默认配置
│   │
│   ├── network/                  # 网络接入层（QUIC统一接入）
│   │   ├── quic/                 # QUIC服务（信令+中转+打洞+P2P数据）
│   │   │   ├── server.go         # QUIC服务器启动/监听
│   │   │   ├── connection.go     # QUIC连接管理
│   │   │   ├── stream.go         # Stream管理（信令流/中转流/数据流）
│   │   │   ├── message.go        # 消息编解码（JSON信令消息）
│   │   │   ├── handler.go        # 消息路由分发
│   │   │   ├── relay.go          # 中转流量转发
│   │   │   └── hole_punch.go     # UDP打洞辅助（复用QUIC端口）
│   │   └── protocol/             # 协议定义
│   │       ├── message.go        # 消息结构体定义
│   │       ├── frame.go          # 端口转发数据帧协议
│   │       ├── codec.go          # 编解码器
│   │       └── crypto.go         # 加密解密
│   │
│   ├── workerpool/               # 并发调度层
│   │   ├── pool.go               # Worker Pool核心实现
│   │   ├── worker.go             # 单个工作协程
│   │   ├── task.go               # 任务定义
│   │   ├── queue.go              # 任务队列
│   │   └── monitor.go            # 监控指标
│   │
│   ├── business/                 # 核心业务层
│   │   ├── user/                 # 用户管理
│   │   │   ├── manager.go        # 用户管理器
│   │   │   ├── auth.go           # 注册/登录/Token
│   │   │   └── password.go       # 密码找回
│   │   ├── device/               # 设备管理
│   │   │   ├── manager.go        # 设备管理器
│   │   │   ├── lifecycle.go      # 生命周期管理
│   │   │   ├── heartbeat.go      # 心跳处理
│   │   │   └── limit.go          # 设备数量限制(10台)
│   │   ├── ip/                   # IP管控
│   │   │   ├── allocator.go      # IP分配器
│   │   │   ├── validator.go      # IP校验器
│   │   │   ├── pool.go           # IP池管理
│   │   │   └── recycler.go       # IP回收器
│   │   ├── nat/                  # NAT探测
│   │   │   ├── detector.go       # NAT类型探测
│   │   │   ├── strategy.go       # 打洞策略
│   │   │   └── stun.go           # STUN协议实现
│   │   ├── p2p/                  # P2P信令（组网+端口转发共用）
│   │   │   ├── signaler.go       # 信令调度器
│   │   │   ├── exchange.go       # 打洞参数交换
│   │   │   └── session.go        # 打洞会话管理
│   │   ├── portforward/          # 端口转发模块（新增）
│   │   │   ├── manager.go        # 端口转发规则管理
│   │   │   ├── listener.go       # 本地端口监听（TCP/UDP）
│   │   │   ├── tunnel.go         # QUIC P2P隧道管理
│   │   │   ├── proxy.go          # 数据双向转发
│   │   │   ├── punch.go          # 批量预打洞管理
│   │   │   ├── fallback.go       # 中转降级处理
│   │   │   └── handler.go        # 规则CRUD HTTP API
│   │   ├── relay/                # 中转服务
│   │   │   ├── service.go        # 中转服务管理
│   │   │   ├── forward.go        # 流量转发
│   │   │   └── limiter.go        # 限速控制
│   │   └── monitor/              # 运维监控
│   │       ├── stats.go          # 统计数据
│   │       ├── alarm.go          # 告警
│   │       └── log_export.go     # 日志导出
│   │
│   ├── cache/                    # 缓存层
│   │   ├── cache.go              # sync.Map缓存封装
│   │   ├── device_cache.go       # 设备缓存
│   │   ├── portforward_cache.go  # 端口转发规则缓存
│   │   └── expire.go             # 过期清理
│   │
│   └── model/                    # 数据模型
│       ├── user.go               # 用户模型
│       ├── token.go              # Token模型
│       ├── device.go             # 设备模型
│       ├── ip_alloc.go           # IP分配模型
│       ├── portforward.go        # 端口转发规则模型
│       └── config.go             # 配置模型
│
├── pkg/                          # 公共工具包
│   ├── logger/                   # 日志组件
│   │   ├── logger.go             # 日志初始化
│   │   └── rotate.go             # 日志轮转
│   ├── errors/                   # 错误处理
│   │   └── errors.go             # 自定义错误类型
│   ├── utils/                    # 通用工具
│   │   ├── ip.go                 # IP工具
│   │   ├── crypto.go             # 加密工具
│   │   ├── validate.go           # 校验工具
│   │   └── email.go              # 邮件发送
│   └── metrics/                  # 指标采集
│       └── prometheus.go         # Prometheus指标
│
├── storage/                      # 数据持久层
│   ├── mysql/                    # MySQL操作
│   │   ├── db.go                 # 数据库连接
│   │   ├── user_repo.go          # 用户仓储
│   │   ├── token_repo.go         # Token仓储
│   │   ├── device_repo.go        # 设备仓储
│   │   ├── ip_repo.go            # IP仓储
│   │   ├── portforward_repo.go   # 端口转发规则仓储（新增）
│   │   └── config_repo.go        # 配置仓储
│   └── migration/                # 数据库迁移
│       └── init.sql              # 初始化SQL
│
├── docker/                       # Docker部署
│   ├── Dockerfile                # 镜像构建
│   └── docker-compose.yml        # 编排配置
│
├── certs/                        # TLS证书
│   ├── server.crt                # 服务端证书
│   └── server.key                # 服务端私钥
│
├── configs/                      # 配置文件
│   ├── config.yaml               # 主配置
│   ├── config.dev.yaml           # 开发环境
│   └── config.prod.yaml          # 生产环境
│
├── scripts/                      # 脚本工具
│   ├── build.sh                  # 构建脚本
│   ├── deploy.sh                 # 部署脚本
│   └── health_check.sh           # 健康检查
│
├── docs/                         # 文档
│   ├── api.md                    # API文档
│   └── deploy.md                 # 部署文档
│
├── tests/                        # 测试文件
│   ├── unit/                     # 单元测试
│   └── integration/              # 集成测试
│
├── go.mod                        # Go模块
├── go.sum
├── Makefile                      # 构建工具
```

---

## 三、核心模块详细设计

### 3.1 网络接入层（QUIC统一接入）

**核心变更**：原设计使用3个服务（WebSocket:8080 + UDP:9001 + TCP:9002），现合并为**1个QUIC服务**，单端口承载所有通信。

#### 3.1.1 QUIC 服务概述

**职责**：设备长连接接入、信令消息收发、Token前置校验、连接生命周期管理、中转流量转发

**端口**：8080/UDP（可配置）

**技术栈**：quic-go（Go语言QUIC实现）

**QUIC通道复用**：

```
一个QUIC连接内，通过多路复用承载不同类型的数据流：

设备A ←──QUIC连接(:8080)──→ 服务端
    │
    ├── Stream 1: 信令流（双向）
    │   ├── AUTH_TOKEN
    │   ├── DEVICE_REGISTER
    │   ├── HEARTBEAT
    │   ├── P2P_REQUEST
    │   └── ...
    │
    ├── Stream 2: 中转流（A→B的数据转发）
    │
    ├── Stream 3: 中转流（另一条转发连接）
    │
    └── Stream N: 按需创建
```

**相比原方案的优势**：

| 对比项 | 原方案（3端口） | QUIC方案（1端口） |
|--------|---------------|------------------|
| 端口数量 | 3个（8080+9001+9002） | 1个（8080） |
| 加密 | 需要额外配置TLS | 内置TLS 1.3 |
| 连接建立 | TCP三次握手+TLS握手 | 1-RTT（首次），0-RTT（重连） |
| 多路复用 | 不支持（每连接独立TCP） | 原生支持（Stream复用） |
| 队头阻塞 | 有（TCP特性） | 无（Stream独立） |
| 网络切换 | 连接断开，重新握手 | 连接迁移，不断连 |
| 部署复杂度 | 开放3个端口 | 开放1个端口 |

#### 3.1.2 QUIC 连接建立与认证

```
设备发起 QUIC 连接（UDP :8080）
    │
    ▼
QUIC 握手（内置 TLS 1.3，1-RTT）
    │
    ▼
打开信令流（首字节 0x01 标识信令流类型）
    │
    ▼
发送 auth 认证消息：
  {token, device_key, device_name, lan_ip, os_type}
    │
    ▼
验证 Token 有效性
    │
    ├── 无效 → 返回错误，关闭连接
    │
    └── 有效 → 根据 device_key 查找设备
        │
        ├── 设备已存在 → 返回已有设备信息
        │
        └── 设备不存在 → 注册新设备
            │
            ▼
        写入 nl_device 表
            │
            ▼
        缓存设备状态
    │
    ▼
更新设备可选字段（os_type / lan_ip / device_name）
    │
    ▼
调用 DeviceOnline 标记上线
    │
    ├── 更新缓存：Online, ConnID, DeviceName, PublicAddr, LocalAddr
    │
    └── 更新数据库：status=1, last_heartbeat, device_name, lan_ip, public_ip 等
        （所有字段使用 COALESCE 保护，空值不覆盖已有数据）
    │
    ▼
返回 auth_resp：{device_code}
```

**连接管理要点**：
- 单 QUIC 连接绑定单设备（Connection ↔ DeviceID）
- Token 无效立即关闭连接
- 空闲超时自动断开（默认 60 秒无消息）
- 异常断连自动触发离线流程
- 网络切换（WiFi↔4G）时 QUIC 自动迁移连接，不断连
- 重连时支持 0-RTT 快速恢复
- `device_key` 是设备唯一标识，存储在 `nl_device.device_id` 列
- 心跳仅更新缓存 LastSeen，不做数据库写操作

#### 3.1.3 消息路由（信令流）

信令流使用双向 Stream，消息格式为 4 字节大端序长度前缀 + JSON：

| 消息类型 | 方向 | 处理模块 | 说明 |
|---------|------|---------|------|
| `auth` | 客户端→服务端 | quic.handler | 认证（token + device_key + device_name + lan_ip + os_type） |
| `auth_resp` | 服务端→客户端 | quic.handler | 认证响应（device_code） |
| `heartbeat` | 客户端→服务端 | cache | 心跳（仅 timestamp，仅更新缓存） |
| `heartbeat_resp` | 服务端→客户端 | cache | 心跳响应（timestamp） |
| `punch_request` | 客户端→服务端 | p2p.signaler | P2P 打洞请求 |
| `punch_offer` | 服务端→客户端 | p2p.signaler | 打洞参数下发 |
| `punch_answer` | 客户端→服务端 | p2p.signaler | 打洞应答 |
| `rule_create` | 客户端→服务端 | portforward.manager | 创建端口转发规则 |
| `rule_delete` | 客户端→服务端 | portforward.manager | 删除端口转发规则 |
| `rule_list` | 客户端→服务端 | portforward.manager | 查询端口转发规则列表 |

#### 3.1.4 中转服务（复用QUIC连接）

P2P失败时，通过QUIC的可靠流进行中转：

```
设备A                    服务端                    设备B
  │                        │                        │
  │ 打洞失败，请求中转      │                        │
  │ ──────────────────────→│                        │
  │                        │ 通知设备B建立中转流      │
  │                        │ ──────────────────────→│
  │                        │                        │
  │ 打开中转Stream         │         打开中转Stream  │
  │ ←──────────────────────┼───────────────────────→│
  │                        │                        │
  │    双向转发数据（通过服务端QUIC中转Stream）        │
  │ ←══════════════════════╪══════════════════════→│
```

**中转设计要点**：
- 复用已有的QUIC连接，不需要额外建立TCP连接
- 每条中转连接对应一个独立的QUIC Stream
- 端到端加密，服务端只做透明转发，不解密
- 可配置限速策略（每用户独立）

#### 3.1.5 UDP打洞辅助（复用QUIC端口）

**重要说明**：QUIC本身基于UDP，设备间P2P打洞仍然需要UDP能力。

**方案**：打洞协商通过QUIC信令流完成，打洞探测包复用同一UDP端口。

```
打洞流程（全部通过QUIC :8080）：

1. 设备A通过信令流发送打洞请求
   设备A → 服务端(QUIC信令流) → 设备B

2. 服务端交换双方公网地址信息
   设备A ← 服务端(QUIC信令流) ← 设备B

3. 双方直接发送UDP打洞包（复用:8080端口）
   设备A → 设备B (UDP :8080)
   设备B → 设备A (UDP :8080)

4. NAT映射建立，P2P通道打通
   设备A ════════════════ 设备B
```

**打洞包识别**：通过Magic Number区分QUIC包和打洞探测包。

```
UDP包到达 :8080
    │
    ▼
检查首字节
    │
    ├── QUIC包（首字节 0xC0~0xFF）→ QUIC协议栈处理
    │
    └── 打洞探测包（Magic 0x4E4C）→ 打洞服务处理
```
- 可配置限速策略
- 流量统计计入监控指标

---

### 3.2 并发调度层（Worker Pool）

#### 3.2.1 核心参数配置

```yaml
worker_pool:
  worker_count: 30          # 工作协程数（20-50）
  queue_capacity: 1500      # 队列最大容量
  task_timeout_ms: 3000     # 单任务超时（3秒）
  monitor_interval_s: 10    # 监控上报间隔
```

#### 3.2.2 任务类型分类

| 优先级 | 任务类型 | 超时时间 | 失败策略 |
|--------|---------|---------|----------|
| HIGH | Token验证、心跳处理 | 2秒 | 丢弃+日志 |
| MEDIUM | 设备注册、打洞信令 | 3秒 | 重试1次 |
| LOW | 日志写入、状态同步 | 5秒 | 丢弃 |

---

### 3.3 核心业务层

#### 3.3.1 用户管理模块

**职责**：用户注册、邮箱验证、登录、Token管理、密码找回

**核心流程**：

```go
// 用户注册
type UserRegisterReq struct {
    Email    string `json:"email"`    // 邮箱
    Password string `json:"password"` // 密码（≥8位，字母+数字）
    Nickname string `json:"nickname"` // 昵称
}

// 用户登录响应
type UserLoginResp struct {
    Token     string `json:"token"`      // UserToken
    ExpiresAt int64  `json:"expires_at"` // 过期时间（永久为0）
}

// Token刷新
type TokenRefreshResp struct {
    NewToken  string `json:"new_token"`  // 新Token
    OldToken  string `json:"old_token"`  // 原Token（已失效）
}
```

#### 3.3.2 设备管理模块

**职责**：设备 Token 鉴权、上线、心跳、离线、删除、数量限制

**设备上线流程**：

```
客户端发送 auth 消息（token + device_key + device_name + lan_ip + os_type）
    │
    ▼
验证 Token 有效性
    │
    ▼
根据 device_key 查询设备
    │
    ├── 设备已存在 → 返回已有设备信息
    │
    └── 设备不存在 → 注册新设备
        │
        ▼
    查询用户设备数量
        │
        ▼
    检查是否≥10台
        │
        ├── 是 → 拒绝，返回错误码：DEVICE_LIMIT_EXCEEDED
        │
        └── 否 → 写入 nl_device 表（device_id = device_key）
    │
    ▼
更新设备可选字段（os_type / lan_ip / device_name）
    │
    ▼
调用 DeviceOnline 标记上线
    │
    ├── 更新缓存：Online=true, ConnID, DeviceName, PublicAddr, LocalAddr
    │
    └── 更新数据库：status=1, last_heartbeat, device_name, lan_ip, public_ip 等
    │
    ▼
返回：device_id（自增ID）+ assigned_ip（已分配虚拟IP）
```

设备上线 → 更新设备状态 → 推送上线数据给刚上线的设备 + 广播给其他在线设备

【上线后增量消息广播】
→ 服务端向除当前设备外的所有在线设备广播 device_online 消息
→ 注意：全量数据（设备列表、端口转发规则、组网设备列表）由客户端上线后主动通过HTTP接口拉取

**心跳处理**：
- 心跳仅携带 timestamp
- 服务端仅更新内存缓存中的 LastSeen 时间
- 不做数据库写操作
- 连续 3 次心跳超时（9 秒）标记设备离线

**设备列表数据结构**：

```go
type DeviceInfo struct {
    DeviceID    string `json:"device_id"`    // 设备ID
    DeviceName  string `json:"device_name"`  // 设备名称
    GroupName   string `json:"group_name"`   // 分组
    Status      int    `json:"status"`       // 0离线 1在线
    VirtualIP   string `json:"virtual_ip"`   // 虚拟IP
    LanIP       string `json:"lan_ip"`       // 内网IP
    LanSubnet   string `json:"lan_subnet"`   // 内网网段
    PublicIP    string `json:"public_ip"`    // 公网IP
    PublicPort  int    `json:"public_port"`  // 公网端口
    NATType     string `json:"nat_type"`     // NAT类型
    LastSeen    int64  `json:"last_seen"`    // 最后活跃时间戳
}

type UserDeviceListResp struct {
    MyDevice    DeviceInfo   `json:"my_device"`    // 本设备信息
    DeviceList  []DeviceInfo `json:"device_list"`  // 用户所有设备
}
```

#### 3.3.3 虚拟IP管控模块

**职责**：IP分配、查重、回收、防冲突

**网段白名单**：
- `10.0.0.0/8`
- `172.16.0.0/12`
- `192.168.0.0/16`

**双重防冲突机制**：

```
①代码层：内存sync.Map实时查重
         │
         ▼ 通过？
②MySQL层：唯一索引约束兜底
         │
         ▼ 写入成功？
③更新缓存：DeviceID ↔ IP绑定关系
```

#### 3.3.4 按需P2P打洞模块

**职责**：按需触发打洞、信令交换

**按需打洞流程**：

```
设备A请求连接设备B（用户主动触发）
    │
    ▼
验证A和B属于同一用户
    │
    ▼
检查B是否在线
    │
    ▼
获取B的网络信息
    │
    ▼
通过WebSocket发送给A：B的public_ip, public_port, nat_type
    │
    ▼
通过WebSocket发送给B：A的public_ip, public_port, nat_type
    │
    ▼
A和B开始P2P打洞（客户端自行完成）
    │
    ▼
（10秒超时，失败重试3次，3次失败后中转）
```

**打洞参数**：
- 单次超时：10秒
- 重试次数：3次
- 总超时：30秒
- 失败后：中转模式

#### 3.3.5 中转服务模块

**职责**：P2P失败时兜底转发流量

**限速配置**：

```yaml
relay:
  enable: true              # 是否启用中转
  bandwidth_limit: "10Mbps" # 限速值（可配置：不限速/10Mbps/50Mbps等）
  limit_per_user: true      # 是否每用户独立限速
```

#### 3.3.6 端口转发模块

**职责**：设备间通过P2P隧道实现端口级流量转发，独立于组网，不依赖TUN虚拟网卡。

**核心数据结构**：

```go
type PortForwardRule struct {
    ID             uint64 `json:"id"`              // 规则ID
    UserID         uint64 `json:"user_id"`         // 所属用户ID
    RuleName       string `json:"rule_name"`       // 规则名称
    SourceDeviceID string `json:"source_device_id"` // 源设备ID
    TargetDeviceID string `json:"target_device_id"` // 目标设备ID
    Protocol       string `json:"protocol"`        // tcp/udp
    LocalPort      int    `json:"local_port"`      // 源设备本地监听端口
    TargetPort     int    `json:"target_port"`     // 目标设备服务端口
    Status         int    `json:"status"`          // 0禁用 1启用
}

type PortForwardCreateReq struct {
    RuleName       string `json:"rule_name"`        // 规则名称
    SourceDeviceID string `json:"source_device_id"` // 源设备ID
    TargetDeviceID string `json:"target_device_id"` // 目标设备ID
    Protocol       string `json:"protocol"`         // tcp/udp
    LocalPort      int    `json:"local_port"`       // 源设备本地监听端口
    TargetPort     int    `json:"target_port"`      // 目标设备服务端口
}
```

创建规则时必须校验源设备和目标设备是否都在线：
- 查询缓存确认源设备 Online=true，否则返回错误"源设备离线，无法创建规则"
- 查询缓存确认目标设备 Online=true，否则返回错误"目标设备离线，无法创建规则"
- 双端在线才允许创建，创建后推送 portforward_rule_added 增量消息给源设备和目标设备

**信令消息类型**：

```go
// 设备上线 → 服务端推送端口转发规则列表
type PortForwardRuleSync struct {
    Rules []PortForwardRule `json:"rules"` // 该设备作为源设备的所有启用规则
}

// 批量打洞请求（源设备→服务端→目标设备）
type PortForwardBatchPunchReq struct {
    TargetDeviceID string `json:"target_device_id"` // 目标设备ID
    RuleIDs        []uint64 `json:"rule_ids"`       // 关联的规则ID列表
}

// 打洞响应（目标设备→服务端→源设备）
type PortForwardPunchResp struct {
    TargetDeviceID string `json:"target_device_id"` // 目标设备ID
    PublicIP       string `json:"public_ip"`        // 公网IP
    PublicPort     int    `json:"public_port"`      // 公网端口
    NATType        string `json:"nat_type"`         // NAT类型
}

// 隧道状态通知
type PortForwardTunnelStatus struct {
    TargetDeviceID string `json:"target_device_id"` // 目标设备ID
    Status         int    `json:"status"`           // 0=断开 1=已连接 2=中转模式
}
```

#### 增量消息架构设计

**设计原则**：全量数据通过HTTP接口拉取（设备上线时一次性），增量消息通过QUIC信令流推送（持续）。

**6种增量消息类型**：

| 消息类型 | 触发事件 | 推送范围 | 载荷 |
|----------|----------|----------|------|
| `device_online` | 设备上线 | 除触发设备外的所有在线设备 | 设备基本信息 |
| `device_offline` | 设备下线 | 除触发设备外的所有在线设备 | 设备ID |
| `mesh_device_joined` | 设备加入组网 | 除触发设备外的所有在线设备 | 设备Code + 虚拟IP |
| `mesh_device_left` | 设备移除组网 | 除触发设备外的所有在线设备 | 设备Code |
| `portforward_rule_added` | 新增端口转发规则 | 源设备 + 目标设备 | 规则详情 |
| `portforward_rule_deleted` | 删除端口转发规则 | 源设备 + 目标设备 | 规则Code |

**服务端实现要点**：
- 设备上线时：调用 `BroadcastToOthers(deviceID, deviceOnlineMsg)` 广播 device_online
- 设备下线时：调用 `BroadcastToOthers(deviceID, deviceOfflineMsg)` 广播 device_offline
- 设备加入组网时：调用 `BroadcastToOthers(deviceID, meshJoinedMsg)` 广播 mesh_device_joined
- 设备移除组网时：调用 `BroadcastToOthers(deviceID, meshLeftMsg)` 广播 mesh_device_left
- 创建端口转发规则后：调用 `SendToDevice(sourceDeviceID, ruleAddedMsg)` + `SendToDevice(targetDeviceID, ruleAddedMsg)`
- 删除端口转发规则后：调用 `SendToDevice(sourceDeviceID, ruleDeletedMsg)` + `SendToDevice(targetDeviceID, ruleDeletedMsg)`

---

### 3.4 数据持久层

#### 3.4.1 MySQL 数据库设计

**数据库名**：`nlink_db`  
**字符集**：`utf8mb4`  
**引擎**：`InnoDB`

**核心表**：
- `nl_user` - 用户表
- `nl_user_token` - Token表
- `nl_device` - 设备表
- `nl_ip_alloc` - IP分配表
- `nl_port_forward_rules` - 端口转发规则表

（详见服务端详细设计文档）

#### 3.4.2 内存缓存设计

**设备缓存结构**：

```go
type DeviceCache struct {
    data sync.Map  // Key: DeviceID, Value: *CacheItem
}

type CacheItem struct {
    DeviceID    string    // 设备ID
    UserID      int64     // 所属用户ID
    Status      int8      // 在线状态
    PublicIP    string    // 公网IP
    PublicPort  int       // 公网端口
    NATType     string    // NAT类型
    LanSubnet   string    // 内网网段
    LastSeen    time.Time // 最后活跃时间
    Conn        *Connection // WebSocket连接
}
```

**端口转发规则缓存结构**：

```go
type PortForwardCache struct {
    // Key: source_device_id, Value: []*PortForwardRuleCache
    // 源设备上线时加载该设备的所有启用规则到内存
    data sync.Map
}

type PortForwardRuleCache struct {
    RuleID         uint64
    SourceDeviceID string
    TargetDeviceID string
    Protocol       string // tcp/udp
    LocalPort      int
    TargetPort     int
    Status         int    // 0禁用 1启用
}
```

缓存策略：
- 源设备上线时，从MySQL加载该设备的所有启用规则到内存
- 规则变更时（创建/更新/删除），通过WebSocket推送更新缓存
- 源设备离线时，清理对应缓存，但MySQL规则保留

---

## 四、核心流程时序图

### 4.1 用户注册登录流程

```
用户端                          服务端
  │                              │
  │──①提交注册信息─────────────►│
  │  (email, password, nickname) │
  │                              │──②校验信息
  │                              │──③写入nl_user
  │                              │──④生成验证Token
  │                              │──⑤发送验证邮件
  │◄──⑥返回"请查收邮件"─────────│
  │                              │
  │──⑦点击邮件链接─────────────►│
  │                              │──⑧验证Token
  │                              │──⑨激活账号
  │◄──⑩激活成功────────────────│
  │                              │
  │──⑪登录请求─────────────────►│
  │  (email, password)           │──⑫验证密码
  │                              │──⑬生成Token
  │◄──⑭返回Token───────────────│
  │                              │
```

### 4.2 设备上线流程

```
客户端                              服务端
  │                                    │
  │──①建立 QUIC 连接─────────────────►│
  │                                    │──②QUIC 握手（TLS 1.3）
  │                                    │
  │──③打开信令流（首字节 0x01）───────►│
  │                                    │
  │──④发送 auth 消息─────────────────►│
  │   {token, device_key,              │──⑤验证 Token
  │    device_name, lan_ip, os_type}   │──⑥根据 device_key 查找/注册设备
  │                                    │──⑦更新设备信息
  │                                    │──⑧调用 DeviceOnline 标记上线
  │                                    │   （更新缓存 + 数据库）
  │◄──⑨返回 auth_resp────────────────│
  │   {device_id, assigned_ip}         │
  │                                    │──上线后增量消息广播：
  │                                    │   └── 推送给除当前设备外的所有在线设备：
  │                                    │       device_online 消息
  │                                    │
  │                                    │──全量数据由客户端主动通过HTTP接口拉取：
  │                                    │   GET /api/devices（设备列表）
  │                                    │   GET /api/rules（端口转发规则）
  │                                    │   GET /api/mesh/devices（组网设备列表）
  │                                    │
  │──⑩启动心跳（每3秒, timestamp）───►│──⑪更新缓存 LastSeen
  │◄──⑫心跳响应（timestamp）─────────│
  │                                    │
```

### 4.3 按需P2P打洞流程

```
设备A                          服务端                    设备B
  │                              │                          │
  │──①发起连接B请求───────────►│                          │
  │  (target_device_id)          │──②验证同属用户──────────│
  │                              │──③检查B在线状态─────────►│
  │                              │◄──④返回B状态────────────│
  │                              │                          │
  │                              │──⑤获取B网络信息          │
  │◄──⑥返回B信息───────────────│                          │
  │  (public_ip, port, nat_type) │                          │
  │                              │                          │
  │                              │──⑦发送A信息给B─────────►│
  │                              │                          │
  │◄════════════⑧开始P2P打洞══════════════════════════════►│
  │  (10秒超时，3次重试)          │                          │
  │                              │                          │
  │  IF 成功                     │                          │
  │    └──► P2P直连通信          │                          │
  │  ELSE                        │                          │
  │    └──► 中转模式             │                          │
  │       (通过服务端转发)        │                          │
```

### 4.4 设备离线重上后重新打洞流程

```
设备B(离线)                    服务端                    设备A(在线)
  │                              │                          │
  │──①重新上线─────────────────►│                          │
  │                              │──②更新B状态为在线        │
  │                              │──③推送状态变更──────────►│
  │◄──④上线成功────────────────│                          │
  │                              │                          │
  │                              │                          │──⑤收到B上线通知
  │                              │                          │──⑥重新判定连接模式
  │                              │                          │──⑦如跨网段，重新打洞
  │                              │                          │
```

---

## 五、并发与性能设计

### 5.1 性能指标

| 指标 | 目标值 | 测试方法 |
|------|--------|----------|
| 客户端启动时间 | ≤3秒 | 端到端计时 |
| 按需打洞耗时 | ≤30秒（3次×10s） | 双设备测试 |
| 心跳处理延迟 | ≤20ms | 批量压测 |
| 单服务承载设备数 | ≥1000 | 并发连接压测 |
| 空载内存占用 | ≤512MB | 资源监控 |
| 数据库读写QPS | ≥500 | Benchmark |

### 5.2 Worker Pool 配置建议

| 云服务器配置 | Worker数 | 队列容量 | 预估承载 |
|----------|---------|---------|----------|
| 入门型（2C4G） | 20 | 800 | 500设备 |
| 标准型（4C8G） | 30 | 1000 | 1000设备 |
| 高配型（8C16G） | 50 | 2000 | 2000+设备 |
| 企业型（16C32G） | 80 | 3000 | 5000+设备 |

---

## 六、异常容错与自愈

### 6.1 故障场景与应对策略

| 故障场景 | 影响范围 | 自愈策略 | 恢复时间 |
|----------|---------|----------|----------|
| MySQL闪断 | 数据写入 | 缓存兜底+无限重试 | 秒级恢复 |
| 网络抖动 | 部分连接 | 预留重试窗口 | 10秒内 |
| Worker Pool过载 | 新任务 | 限流拒绝+告警 | 即时 |
| Docker容器重启 | 全服务 | 预热重建缓存 | 30秒内 |
| 恶意攻击 | 安全 | 自动封禁IP | 即时 |

---

## 七、安全设计

### 7.1 安全措施清单

| 安全层面 | 措施 | 实现方式 |
|----------|------|----------|
| 传输安全 | 全链路加密 | WebSocket over TLS (WSS) |
| 信令安全 | 报文签名 | HMAC-SHA256 |
| 数据安全 | 中转不解密 | 密文透传，无密钥 |
| 访问控制 | Token校验 | 连接前置校验 |
| 防攻击 | 连接限流 | IP封禁+频次限制 |
| 隐私保护 | 日志脱敏 | 不打印明文IP/端口 |
| Token安全 | 手动刷新 | 刷新后原Token立即失效 |

---

## 八、部署架构

### 8.1 Docker Compose 配置

```yaml
version: '3.8'

services:
  nlink-server:
    build:
      context: .
      dockerfile: docker/Dockerfile
    container_name: nlink-server
    restart: always
    ports:
      - "8080:8080/udp"  # QUIC统一端口（信令+中转+打洞）
    environment:
      - DB_HOST=mysql
      - DB_PORT=3306
      - DB_NAME=nlink_db
      - DB_USER=nlink
      - DB_PASSWORD=${DB_PASSWORD}
      - WORKER_COUNT=30
    volumes:
      - ./configs:/app/configs
      - ./logs:/app/logs
    depends_on:
      - mysql
    networks:
      - nlink-network

  mysql:
    image: mysql:8.0
    container_name: nlink-mysql
    restart: always
    environment:
      - MYSQL_ROOT_PASSWORD=${MYSQL_ROOT_PASSWORD}
      - MYSQL_DATABASE=nlink_db
      - MYSQL_USER=nlink
      - MYSQL_PASSWORD=${DB_PASSWORD}
    volumes:
      - mysql-data:/var/lib/mysql
      - ./storage/migration/init.sql:/docker-entrypoint-initdb.d/init.sql
    ports:
      - "3306:3306"
    networks:
      - nlink-network

volumes:
  mysql-data:

networks:
  nlink-network:
    driver: bridge
```

---

## 九、配置管理

### 9.1 配置文件示例

```yaml
# configs/config.prod.yaml
server:
  name: "nlink-server"
  version: "1.0.0"
  
network:
  quic_port: 8080          # QUIC统一端口（UDP），承载信令+中转+打洞
  idle_timeout: 60s
  max_connections: 2000
  tls:
    cert_file: "./certs/server.crt"  # TLS证书（自签名或CA签发）
    key_file: "./certs/server.key"   # TLS私钥

worker_pool:
  worker_count: 30
  queue_capacity: 1500
  task_timeout: 3s

database:
  driver: "mysql"
  host: "127.0.0.1"
  port: 3306
  database: "nlink_db"
  username: "nlink"
  password: "${DB_PASSWORD}"
  max_open_conns: 50
  max_idle_conns: 20
  conn_max_lifetime: 300s

cache:
  heartbeat_timeout: 9s
  ip_recycle_interval: 30m

user:
  max_devices: 10           # 每用户最大设备数
  token_default_permanent: true  # Token默认永久有效

p2p:
  hole_punch_timeout: 10s   # 单次打洞超时
  max_retry: 3              # 最大重试次数
  on_demand: true           # 按需打洞

relay:
  enable: true
  bandwidth_limit: "10Mbps" # 中转限速
  limit_per_user: true      # 每用户独立限速

port_forward:
  enable: true
  max_rules_per_user: 50          # 每用户最大规则数
  max_conns_per_rule: 100         # 每条规则最大并发连接数
  batch_punch:
    enabled: true                 # 启用设备上线预打洞
    max_concurrent: 5             # 最大并发打洞数
    punch_timeout: 10s            # 单次打洞超时
    punch_retry: 3                # 打洞重试次数
    retry_interval: 30s           # 重试间隔
  # QUIC通道配置
  quic:
    max_idle_timeout: 300s          # QUIC连接空闲超时
    max_stream_per_conn: 100        # 单连接最大Stream数
    keep_alive_period: 10s          # QUIC心跳保活间隔
    max_incoming_streams: 100       # 最大并发入站流
  # 隧道生命周期配置
  tunnel:
    heartbeat_interval: 15s       # 应用层心跳间隔
    heartbeat_timeout: 45s        # 心跳超时
    idle_timeout: 300s            # 空闲隧道超时（无连接无心跳）
    reconnect_interval: 10s       # 断线重连间隔
    max_reconnect: 5              # 最大重连次数
  conn_idle_timeout: 300s         # 单连接空闲超时

log:
  level: "info"
  output: "./logs/server.log"
  max_size: 100  # MB
  max_backups: 10
  max_age: 30    # days
  compress: true
```

---

## 十、上线验收清单

| 序号 | 验收项 | 验收标准 | 状态 |
|------|--------|----------|------|
| 1 | 用户注册 | 邮箱注册成功，发送验证邮件 | ☐ |
| 2 | 邮箱验证 | 点击链接激活账号 | ☐ |
| 3 | 用户登录 | 返回有效Token | ☐ |
| 4 | Token刷新 | 刷新后原Token失效 | ☐ |
| 5 | 密码找回 | 邮箱重置密码流程完整 | ☐ |
| 6 | 设备上线 | 携带Token成功上线 | ☐ |
| 7 | 设备数量限制 | 超过10台拒绝上线 | ☐ |
| 8 | 设备列表 | 返回用户所有设备信息 | ☐ |
| 9 | 设备命名/分组 | 可修改设备名称和分组 | ☐ |
| 10 | 设备删除 | 删除后立即释放IP | ☐ |
| 11 | 内网直连 | 同网段设备直接连接 | ☐ |
| 12 | 按需P2P打洞 | 跨网段设备触发打洞 | ☐ |
| 13 | 打洞参数 | 10秒超时，3次重试 | ☐ |
| 14 | 中转降级 | 3次失败后自动中转 | ☐ |
| 15 | 中转限速 | 限速配置生效 | ☐ |
| 16 | 状态推送 | 设备离线重上推送通知 | ☐ |
| 17 | Worker Pool | 高并发下运行稳定 | ☐ |
| 18 | Docker部署 | 一键部署成功 | ☐ |
| 19 | 端口转发规则CRUD | 创建/查询/更新/删除规则正常 | ☐ |
| 20 | 端口转发TCP转发 | TCP端口转发P2P直连正常 | ☐ |
| 21 | 端口转发UDP转发 | UDP端口转发P2P直连正常 | ☐ |
| 22 | 端口转发中转降级 | P2P失败后自动降级中转正常 | ☐ |
| 23 | 端口转发规则同步 | 规则变更实时推送到设备 | ☐ |
| 24 | 端口转发设备离线处理 | 源/目标设备离线规则自动暂停 | ☐ |

---

## 十一、附录

### 11.1 消息协议格式

**QUIC信令消息格式**：

信令通过QUIC双向Stream传输，消息格式为4字节大端序长度前缀 + JSON Body：

```
+------------------+-------------------+
| Length (4 bytes)  | JSON Body         |
| Big-endian uint32 | (Length bytes)    |
+------------------+-------------------+
```

JSON Body格式：
```json
{
  "type": "auth",
  "request_id": "optional-request-id",
  "device_id": 123,
  "payload": { ... }
}
```

**信令消息类型**：

| type | 方向 | 说明 |
|------|------|------|
| `auth` | 客户端→服务端 | 认证（token, device_key, device_name, lan_ip, os_type） |
| `auth_resp` | 服务端→客户端 | 认证响应（success, device_code, error） |
| `heartbeat` | 客户端→服务端 | 心跳（仅 timestamp） |
| `heartbeat_resp` | 服务端→客户端 | 心跳响应（timestamp） |
| `device_online` | 服务端→客户端 | 设备上线通知广播 |
| `device_offline` | 服务端→客户端 | 设备离线通知广播 |
| `device_list` | 服务端→客户端 | 设备列表 |
| `virtual_ip_assigned` | 服务端→客户端 | 虚拟IP分配通知 |
| `punch_request` | 客户端→服务端 | P2P 打洞请求 |
| `punch_offer` | 服务端→客户端 | 打洞参数下发 |
| `punch_answer` | 客户端→服务端 | 打洞应答 |
| `punch_result` | 服务端→客户端 | 打洞结果 |
| `rule_create` | 客户端→服务端 | 创建端口转发规则 |
| `rule_delete` | 客户端→服务端 | 删除端口转发规则 |
| `rule_list` | 客户端→服务端 | 查询规则列表 |
| `rule_create_resp` | 服务端→客户端 | 规则创建响应 |
| `rule_delete_resp` | 服务端→客户端 | 规则删除响应 |
| `rule_list_resp` | 服务端→客户端 | 规则列表响应 |
| `error` | 服务端→客户端 | 错误响应 |

**认证消息格式（auth）**：
```json
{
  "type": "auth",
  "request_id": "req-12345",
  "payload": {
    "token": "用户token",
    "device_key": "设备唯一标识",
    "device_name": "设备名称",
    "lan_ip": "192.168.1.100",
    "os_type": "windows"
  }
}
```

**认证响应格式（auth_resp）**：
```json
{
  "type": "auth_resp",
  "request_id": "req-12345",
  "payload": {
    "success": true,
    "device_code": "01JEXXXXXXXXXXXXXXXXXXX",
    "error": ""
  }
}
```

**心跳消息格式（heartbeat）**：
```json
{
  "type": "heartbeat",
  "device_id": 123,
  "payload": {
    "timestamp": 1700000000
  }
}
```

**心跳响应格式（heartbeat_resp）**：
```json
{
  "type": "heartbeat_resp",
  "payload": {
    "timestamp": 1700000000
  }
}
```

**端口转发数据通道（QUIC Stream）**：

端口转发的P2P数据通道通过设备间QUIC连接的独立Stream传输：

```
源设备 ←──QUIC P2P连接──→ 目标设备
    │
    ├── Stream 1: 规则A (local_port:8080 → target_port:8080)
    │   ├── OPEN帧（请求建立连接）
    │   ├── DATA帧（TCP数据双向传输）
    │   └── CLOSE帧（连接关闭）
    │
    ├── Stream 2: 规则B (local_port:3306 → target_port:3306)
    │   └── ...
    │
    └── Stream N: 按需创建

Stream内数据帧格式：
  0                   1                   2                   3
  0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 │      Magic (0x4E4C)           │    Version    │    Type       │
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 │                      Payload Length (32bit)                    │
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
 │                      Payload (变长)                            │
 +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+

 Type:
   0x01 = OPEN       请求建立连接（携带target_port）
   0x02 = OPEN_ACK   确认连接建立
   0x03 = DATA       TCP数据传输
   0x04 = UDP_DATA   UDP数据报传输
   0x05 = CLOSE      连接关闭
   0x06 = HEARTBEAT  应用层心跳保活
```

### 11.2 错误码定义

| 错误码 | 含义 | 处理建议 |
|--------|------|----------|
| 1001 | Token无效 | 重新登录 |
| 1002 | Token已过期 | 刷新Token或重新登录 |
| 1003 | 设备数量已达上限 | 删除旧设备后再添加 |
| 1004 | 用户未激活 | 查收邮件激活账号 |
| 1005 | 密码错误 | 检查密码或找回密码 |
| 2001 | 目标设备离线 | 等待设备上线 |
| 2002 | 打洞超时 | 已降级为中转模式 |
| 3001 | 数据库异常 | 稍后重试 |
| 4001 | 端口转发规则不存在 | 检查规则ID |
| 4002 | 本地端口已被占用 | 更换本地端口 |
| 4003 | 端口转发规则数量超限 | 删除不用的规则 |
| 4004 | 源设备不属于当前用户 | 检查设备归属 |
| 4005 | 目标设备不属于当前用户 | 检查设备归属 |
| 4006 | 源设备离线 | 等待设备上线后再操作 |
| 4007 | 目标设备离线 | 等待设备上线 |
| 4008 | 端口转发P2P打洞失败 | 已降级为中转模式 |
| 4009 | 端口转发中转也失败 | 检查网络连接 |

### 11.3 关键依赖库

| 依赖 | 版本 | 用途 |
|------|------|------|
| quic-go/quic-go | v0.40+ | QUIC协议实现（信令+中转+P2P数据通道）|
| go-sql-driver/mysql | v1.7+ | MySQL驱动 |
| golang.org/x/crypto | latest | 加密算法（bcrypt）|
| go.uber.org/zap | v1.24+ | 日志组件 |
| prometheus/client_golang | v1.16+ | 指标采集 |
| spf13/viper | v1.16+ | 配置管理 |

---

**文档版本**：V1.0  
**最后更新**：2026-05-06  
**文档状态**：已审核，可进入开发阶段  
