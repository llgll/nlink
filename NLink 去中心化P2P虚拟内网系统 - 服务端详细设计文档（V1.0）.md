# NLink 去中心化P2P虚拟内网系统 - 服务端详细设计文档（V1.0）

**文档类型**：后端服务端 · 技术详细设计文档（DD）

**适配项目**：NLink P2P 虚拟内网组网系统

**运行环境**：云服务器 / Linux + Docker + MySQL 现成数据库

**开发语言**：Golang

**核心约束**：Worker Pool 强制并发管控、MySQL 持久化、sync.Map 热点缓存、无状态可集群扩容

---

## 1. 总体设计说明

### 1.1 设计目标

本服务端不转发用户业务大流量，只负责全网设备入网管控、心跳状态同步、NAT探测、P2P打洞信令调度、异常兜底中转、全量数据持久化管控。整体轻量化低资源占用，充分发挥云服务器性能优势，全程7×24小时无值守稳定运行，支持后期无缝集群横向扩容，全程对接现成MySQL数据库，无需额外新增部署存储组件。

### 1.2 设计原则（强制遵守）

- **低资源优先**：适配云服务器环境，合理配置资源使用

- **限流防崩优先**：所有业务任务强制接入Worker Pool，禁止裸起无限Goroutine，杜绝服务雪崩

- **数据强一致优先**：用户、虚拟IP、设备台账核心数据，MySQL唯一索引兜底+代码前置双重校验，杜绝脏数据

- **自愈容错优先**：断库、断网、容器重启、瞬时并发峰值，全程自动自愈，不影响组网业务

- **无状态可扩展**：服务节点完全无状态，多节点共享同一MySQL，后期直接扩容集群无需重构代码

### 1.3 外围依赖清单（固定不变）

- 数据库：现有生产 MySQL（自建nlink_db独立业务库，隔离其他数据）

- 缓存：内置内存 sync.Map 分片热点缓存，不额外部署Redis，零运维成本

- 通信：WebSocket 长连接信令通道 + UDP/TCP 双路P2P穿透通道

- 部署：标准Docker容器，云服务器一键部署，后台常驻自启

---

## 2. 整体架构详细设计（四层落地架构）

### 2.1 分层架构总览

从上至下四层解耦，每层职责单一、互不侵入，方便迭代维护、故障定位、并行开发

1. **网络接入层**：端口监听、长连接管理、报文校验、恶意攻击拦截

2. **并发调度层**：全局Worker Pool统一队列、任务排队、限流削峰、协程复用

3. **核心业务层**：用户管理、设备管理、IP管控、NAT探测、P2P信令、流量调度

4. **数据持久层**：MySQL事务落库 + 内存热点缓存双写同步，读写分离提速

### 2.2 每层详细技术设计

#### 2.2.1 网络接入层设计

- 固定端口分离：WebSocket信令单独端口监听，UDP打洞单独端口隔离，互不干扰

- 单连接单设备绑定：一个WebSocket长连接，严格对应一台唯一设备ID，杜绝多设备串连

- Token前置校验：连接建立时先验证UserToken，无效Token直接拒绝

- 前置安全校验：所有上行报文统一格式校验、长度校验、加密签名校验，畸形报文直接丢弃不进入业务逻辑

- 连接生命周期管控：空闲超时自动关连、异常断连自动回收会话、恶意连接直接拉黑封禁

#### 2.2.2 并发调度层核心设计（重点模块）

- 全局单例Worker Pool全局唯一，全局统一管控所有异步任务，不分散创建协程池

- 可动态配置参数：工作协程数量、队列最大积压阈值、任务超时丢弃时长，适配云服务器硬件灵活调优

- 入队任务全覆盖：心跳上报、设备注册、打洞协商、数据库读写、日志写入、状态同步，全部强制入队

- 过载保护机制：队列积压超限直接拒绝新任务，返回标准限流提示，保护CPU/内存不被打满

- 异常隔离：单任务 panic 不影响整体池化调度，自动回收异常协程，打印故障日志告警

#### 2.2.3 核心业务层模块化拆分

按功能拆分为独立子模块，低耦合高内聚，方便单独调试、单独迭代

- 用户注册、登录、Token管理模块

- 设备身份认证与台账模块

- 虚拟IP全局分配与防冲突模块

- NAT 类型全量探测解析模块

- P2P 信令双向协商打洞模块

- 中转服务模块

- 在线状态定时心跳同步模块

#### 2.2.4 数据持久层双架构设计

- 高频读、临时状态、在线会话：全部走内存 sync.Map 分片缓存，毫秒级响应，不频繁查MySQL

- 用户、设备台账、IP占用、配置数据：全部强制MySQL事务落库，保证全局强一致性

- 双写同步策略：写库成功后同步更新缓存，删数据同步清理缓存，杜绝缓存与数据库数据不一致

- 启动全量预热：服务重启自动从MySQL拉取全量有效设备数据，重建内存缓存，业务无缝恢复

---

## 3. 核心模块详细设计（可直接照着编码）

### 3.1 用户管理模块设计

**核心目标**：用户注册、登录、Token管理、密码找回

#### 3.1.1 用户注册流程

```
用户提交注册信息（邮箱、密码、昵称）
    │
    ▼
校验邮箱格式、密码强度
    │
    ▼
检查邮箱是否已注册
    │
    ▼
密码哈希处理（bcrypt）
    │
    ▼
写入MySQL nl_user表（status=0未激活）
    │
    ▼
生成邮箱验证Token
    │
    ▼
发送验证邮件
    │
    ▼
返回"请查收邮件激活"
```

#### 3.1.2 邮箱验证流程

```
用户点击邮件链接
    │
    ▼
验证Token有效性
    │
    ▼
更新nl_user status=1（已激活）
    │
    ▼
返回激活成功
```

#### 3.1.3 用户登录流程

```
用户提交邮箱+密码
    │
    ▼
查询MySQL验证用户存在且已激活
    │
    ▼
bcrypt比对密码
    │
    ▼
生成UserToken（JWT或随机字符串）
    │
    ▼
写入nl_user_token表
    │
    ▼
返回Token给客户端
```

#### 3.1.4 Token刷新流程

```
用户请求刷新Token
    │
    ▼
验证原Token有效
    │
    ▼
生成新Token
    │
    ▼
更新nl_user_token表（原Token标记失效或删除）
    │
    ▼
返回新Token
    │
    ▼
（所有使用原Token的设备需要重新登录）
```

### 3.2 设备全生命周期管理模块设计

**核心目标**：设备Token鉴权、上线、心跳、离线、删除

#### 3.2.1 设备上线流程

```
客户端通过 QUIC 连接到服务端
    │
    ▼
打开信令流（首字节 0x01 标识信令流类型）
    │
    ▼
发送 auth 认证消息：
  - token: 认证令牌
  - device_key: 设备唯一标识（Windows: BIOS UUID）
  - device_name: 设备名称
  - lan_ip: 局域网IP
  - os_type: 操作系统类型 (1=Windows, 2=Linux, 3=macOS, 4=Android, 5=iOS)
    │
    ▼
服务端验证 Token 有效性
    │
    ▼
根据 device_key 查询设备
    │
    ├── 设备已存在 → 返回已有设备信息
    │
    └── 设备不存在 → 注册新设备
        │
        ▼
    写入 nl_device 表（device_id = device_key, device_name, status=offline）
        │
        ▼
    缓存设备状态
    │
    ▼
更新设备可选字段（os_type / lan_ip / device_name）
    │
    ▼
调用 DeviceOnline 标记设备上线
    │
    ├── 更新缓存：Online=true, ConnID, DeviceName, PublicAddr, LocalAddr
    │
    └── 更新数据库：status=1, last_heartbeat, device_name, lan_ip, public_ip 等
        │
        ▼
返回 auth_resp 消息（device_code）
        │
        ▼
【上线后增量消息广播】
        │
        ├── 服务端向除当前设备外的所有在线设备广播 device_online 消息
        │    消息载荷：device_code, device_name, virtual_ip, lan_ip, public_ip, nat_type, status
        │
        └── 注意：全量数据（设备列表、端口转发规则、组网设备列表）
             由客户端上线后主动通过HTTP接口拉取，服务端不通过QUIC推送全量数据
```

**关键设计说明**：

- 认证使用 QUIC 信令流，消息格式为 **4 字节大端序长度前缀 + JSON**
- `device_key` 是设备唯一标识，存储在 `nl_device.device_id` 列
- 新设备注册时 `device_name` 可能为空（客户端可选发送），后续心跳不会更新
- `DeviceOnline` 更新所有字段时使用 `COALESCE(NULLIF(...))` 保护，空值不会覆盖已有数据
- `lan_ip`、`public_ip`、`public_port` 都有 COALESCE 保护
- 设备认证成功后**不自动分配虚拟 IP**，需要后续通过 `virtual_ip_assigned` 消息分配

#### 3.2.2 心跳机制

- 上报周期：3秒
- 心跳消息仅携带 timestamp（时间戳），**不携带设备状态、网络信息**（这些在 auth 时已更新）
- 服务端处理：仅更新内存缓存中的 LastSeen 时间，**不做数据库写操作**
- 超时判定：连续 3 次心跳超时（9秒），标记设备离线
- 离线处理：标记缓存状态为离线，更新数据库 status=0

**心跳请求消息格式**：

```json
{
  "type": "heartbeat",
  "device_id": 123,
  "payload": {
    "timestamp": 1710000000000
  }
}
```

**心跳响应消息格式**：

```json
{
  "type": "heartbeat_resp",
  "payload": {
    "timestamp": 1710000000000
  }
}
```

#### 3.2.3 离线判定

- 连续3次心跳超时（9秒），标记离线
- 心跳超时检测**仅检查内存缓存**（LastSeen 时间），不涉及数据库查询
- 确认离线后更新数据库 status=0
- 10秒内自动回收虚拟IP资源
- 推送状态变更给该用户的其他在线设备

#### 3.2.4 设备删除

```
用户请求删除设备
    │
    ▼
验证用户权限（只能删自己的设备）
    │
    ▼
删除nl_device记录
    │
    ▼
释放虚拟IP（nl_ip_alloc标记释放）
    │
    ▼
清理内存缓存
    │
    ▼
如果设备在线，断开 QUIC 连接
    │
    ▼
返回删除成功
```

### 3.3 虚拟IP管控核心模块设计（组网命脉）

**核心目标**：全网IP永不重复、合法合规、自动回收、全程可控

- 网段白名单拦截：仅放行 10.0.0.0/8、172.16.0.0/12、192.168.0.0/16 标准内网网段

- 双重防冲突机制：①代码层实时内存查重 ②MySQL数据表唯一索引兜底，双保险杜绝IP冲突故障

- IP绑定关系：DeviceID + 虚拟IP + UserID 强绑定

- 自动回收策略：设备删除或离线超阈值，自动解绑IP，放回空闲IP池

### 3.4 NAT探测 + P2P信令协同模块设计

**核心目标**：按需打洞，最大化成功率

#### 3.4.1 按需打洞流程

```
设备A请求连接设备B
    │
    ▼
验证A和B属于同一用户
    │
    ▼
检查B是否在线
    │
    ▼
获取B的网络信息（public_ip, public_port, nat_type）
    │
    ▼
将B的信息发送给A
    │
    ▼
将A的信息发送给B
    │
    ▼
A和B开始P2P打洞（UDP/TCP）
    │
    ▼
（打洞过程不经过服务端，由客户端自行完成）
```

#### 3.4.2 打洞参数

- 单次打洞超时：10秒
- 失败重试次数：3次
- 总超时：30秒
- 3次失败后：客户端降级为中转模式

### 3.5 中转服务模块设计

**职责**：P2P失败时兜底转发流量

- 透明转发，不解密用户数据
- 双端连接绑定（ConnA ↔ ConnB）
- 可配置限速策略（每用户独立）
- 流量统计计入监控指标

### 3.6 端口转发模块设计（P2P直连，独立于组网）

**核心目标**：设备间通过P2P隧道实现端口级别的流量转发，不依赖TUN虚拟网卡，不走虚拟IP。

**与组网的区别**：

| 对比项 | 端口转发 | 组网（虚拟内网） |
|--------|---------|------------------|
| 网络层 | 传输层（TCP/UDP端口级） | 网络层（IP层全通） |
| 是否需要TUN虚拟网卡 | ❌ 不需要 | ✅ 需要 |
| 连接方式 | 两台设备间P2P隧道 | 虚拟网内全通 |
| 粒度 | 单端口 → 单端口 | 全端口全协议 |
| 传输协议 | QUIC（基于UDP，内置TLS 1.3） | WireGuard/TUN |
| 资源消耗 | 低（按需建立） | 较高（常驻TUN+路由） |

#### 3.6.1 端口转发规则模型

每条规则定义：源设备的本地端口 → 目标设备的指定端口，通过P2P隧道直连。

```
源设备 localhost:local_port ──P2P隧道(QUIC)──→ 目标设备:target_port
```

规则归属用户维度，设备信息作为参数：

```
┌────────────────────────────────────────────────────────────┐
│  用户视角（任意设备登录都能看到）                              │
│                                                              │
│  ① 设备A:8080 → 设备B:8080     [启用中]  [编辑] [删除]       │
│  ② 设备A:13306 → 设备C:3306   [已禁用]  [编辑] [删除]       │
│  ③ 设备B:9090 → 设备C:80       [启用中]  [编辑] [删除]       │
└────────────────────────────────────────────────────────────┘

┌────────────────────────────────────────────────────────────┐
│  设备视角（设备A登录时，只执行规则①②）                        │
│                                                              │
│  localhost:8080  → 设备B:8080   [运行中]                     │
│  localhost:13306 → 设备C:3306   [已禁用]                     │
└────────────────────────────────────────────────────────────┘
```

#### 3.6.2 端口转发完整流程

```
【配置流程（Web端创建规则 — 必须双端在线）】
用户在设备列表选择源设备和目标设备 → 配置端口转发规则（本地端口 → 目标端口）
→ 服务端前置校验：
    ├── 校验源设备是否在线（查询缓存 Online=true）
    │    └── 不在线 → 返回错误：“源设备离线，无法创建规则”
    ├── 校验目标设备是否在线（查询缓存 Online=true）
    │    └── 不在线 → 返回错误：“目标设备离线，无法创建规则”
    └── 双端在线 → 校验端口冲突、设备归属、规则数量限制 → 写入MySQL
→ 服务端推送 portforward_rule_added 增量消息给源设备和目标设备
→ 源设备收到后：
    ├── 启动本地端口监听
    └── 建立连接：LAN直连 → P2P打洞（检查连接池） → 中转降级
→ 目标设备收到后：
    └── 更新本地规则列表（UI展示）

【设备上线 → 全量拉取 + 连接建立流程】
源设备上线 → 连接服务端QUIC → auth认证成功
    │
    ▼
客户端主动调用HTTP接口拉取全量数据：
    ├── GET /api/devices → 完整设备列表
    ├── GET /api/rules → 端口转发规则
    └── GET /api/mesh/devices → 组网设备列表
    │
    ▼
客户端解析全量数据：
    ├── 更新本地设备列表
    ├── 解析端口转发规则，启动所有本地端口监听
    └── 确定需要打洞的目标设备：
         ├── 组网设备 → 必须打洞（虚拟IP流量需要）
         ├── 端口转发目标设备 → 需要打洞
         └── 合并去重（组网+端口转发的设备只打一次洞）
    │
    ▼
检查共享P2P连接池 → 已有连接则复用，跳过打洞
    │
    ▼
对无连接的目标设备并行批量打洞（每个目标设备一个协程）
    │
    ├── 同网段 → LAN直连，无需打洞
    │
    ├── 跨网段且目标在线 → P2P打洞
    │   ├── 打洞成功 → 建立QUIC P2P隧道 → 标记隧道就绪
    │   └── 3次失败 → 标记降级中转模式
    │
    └── 目标设备离线 → 标记等待 → 收到 device_online 增量消息时重新触发
    │
    ▼
所有隧道建立完成（成功/降级/等待）
    │
    ▼
进入正常服务状态，等待应用连接

【转发流程（TCP）— 隧道已就绪】
源设备应用连接 localhost:local_port
    │
    ▼
源设备端口转发客户端 accept 连接
    │
    ▼
查找目标设备对应的QUIC P2P隧道
    │
    ├── 隧道已就绪（P2P成功）→ 直接使用
    ├── 降级中转模式 → 使用QUIC中转Stream
    └── 目标设备离线/隧道未就绪 → 拒绝连接，返回错误
    │
    ▼
通过QUIC Stream发送OPEN帧（target_port）
    │
    ▼
目标设备收到OPEN帧 → 连接本地 localhost:target_port
    │
    ▼
双向数据转发：源设备local_conn ↔ QUIC Stream ↔ 目标设备local_conn
    │
    ▼
任一方断开 → 发送CLOSE帧 → 清理两端资源

【转发流程（UDP）— 隧道已就绪】
源设备应用发送UDP数据报到 localhost:local_port
    │
    ▼
查找目标设备对应的QUIC P2P隧道
    │
    ▼
通过QUIC Stream发送UDP_DATA帧（target_port + 数据）
    │
    ▼
目标设备收到 → sendto 本地 localhost:target_port
    │
    ▼
目标设备 recvfrom 响应 → 通过QUIC Stream返回UDP_DATA帧
    │
    ▼
源设备收到 → sendto 应用

【隧道维护流程】
隧道心跳保活（每15秒）
    │
    ├── 心跳正常 → 继续保活
    │
    └── 心跳超时（3次无响应）→ 标记隧道断开
        │
        ▼
    检查目标设备在线状态
        │
        ├── 目标设备在线 → 重新打洞，建立新隧道
        └── 目标设备离线 → 标记等待，目标上线后重新打洞

【规则变更流程】
新增规则 → 检查目标设备是否已有隧道
    ├── 已有隧道 → 复用，启动本地监听即可
    └── 无隧道 → 发起打洞，建立新隧道

删除规则 → 停止本地监听
    └── 检查该目标设备是否还有其他规则
        ├── 有 → 保持隧道
        └── 无 → 关闭隧道，释放资源

收到 device_online 增量消息 → 检查是否有等待中的规则涉及该设备
    └── 有 → 检查共享P2P连接池
         ├── 已有连接 → 复用，标记规则就绪
         └── 无连接 → 触发连接建立（LAN直连 → P2P打洞 → 中转降级）

收到 device_offline 增量消息 → 处理涉及该设备的所有规则
    ├── 关闭到该设备的P2P连接（连接池中引用计数归零则释放）
    └── 标记所有涉及该设备的规则为“等待”状态
```

#### 3.6.2.1 增量消息处理汇总

**服务端推送的6种增量消息及客户端处理逻辑：**

| 消息类型 | 推送范围 | 客户端处理逻辑 |
|----------|----------|----------------|
| `device_online` | 除触发设备外的所有在线设备 | 更新设备列表 + 检查等待中的规则触发连接 |
| `device_offline` | 除触发设备外的所有在线设备 | 更新设备列表 + 清理P2P连接 + 标记规则等待 |
| `mesh_device_joined` | 除触发设备外的所有在线设备 | 更新组网列表 + 检查是否需要触发P2P连接 |
| `mesh_device_left` | 除触发设备外的所有在线设备 | 更新组网列表 |
| `portforward_rule_added` | 源设备 + 目标设备 | 源：启动监听+建立连接；目标：更新规则列表 |
| `portforward_rule_deleted` | 源设备 + 目标设备 | 源：停止监听+清理隧道；目标：更新规则列表 |

#### 3.6.3 P2P数据通道设计（QUIC协议）

打洞成功后，设备间建立QUIC P2P连接，通过独立Stream承载每条端口转发连接：

```
┌──────────────────────────────────────────────────┐
│              QUIC P2P 通道架构                     │
│                                                    │
│  ┌──────────────────────────────────────────────┐ │
│  │         应用层：端口转发数据                    │ │
│  ├──────────────────────────────────────────────┤ │
│  │         帧协议层（自定义帧头）                  │ │
│  ├──────────────────────────────────────────────┤ │
│  │         QUIC Stream（可靠、多路复用）          │ │
│  ├──────────────────────────────────────────────┤ │
│  │         QUIC 连接（内置TLS 1.3）              │ │
│  ├──────────────────────────────────────────────┤ │
│  │         UDP 打洞通道                           │ │
│  └──────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────┘
```

**为什么用QUIC替代KCP？**

| 对比项 | KCP | QUIC |
|--------|-----|------|
| 可靠传输 | ✅ | ✅ |
| 多路复用 | 需要smux库 | 原生支持 |
| 加密 | 需要额外加TLS | 内置TLS 1.3 |
| 连接迁移 | 不支持 | 支持（网络切换不断连） |
| 依赖库 | kcp-go + smux = 2个 | quic-go = 1个 |
| 社区活跃度 | 一般 | 非常活跃（IETF标准） |
| 0-RTT重连 | 不支持 | 支持 |

QUIC参数配置：

```
- MaxIdleTimeout: 300s      // 空闲超时
- MaxIncomingStreams: 100    // 最大并发Stream数
- HandshakeTimeout: 10s     // 握手超时
- KeepAlivePeriod: 10s      // 保活间隔
```

#### 3.6.4 数据帧格式

在QUIC Stream内使用自定义帧协议：

```
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
│      Magic (0x4E4C)           │    Version    │    Type       │
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
│                      Payload Length (32bit)                    │
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
│                      Payload (变长)                            │
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+

Type定义：
  0x01 = OPEN       // 请求建立连接（携带target_port）
  0x02 = OPEN_ACK   // 确认连接建立
  0x03 = DATA       // TCP数据传输
  0x04 = UDP_DATA   // UDP数据报传输
  0x05 = CLOSE      // 连接关闭
  0x06 = HEARTBEAT  // 隧道心跳保活

说明：
  每条端口转发连接对应一个独立的QUIC Stream
  Stream内使用帧协议区分不同的操作类型
  QUIC本身保证Stream内数据的可靠性和顺序性
```

#### 3.6.5 降级中转设计

当P2P打洞3次失败后，自动降级走服务端中转：

```
源设备                      服务端                      目标设备
  │                           │                           │
  │ 打洞失败，请求中转         │                           │
  │ ─────────────────────────→│                           │
  │                           │ 通知目标设备建立中转连接    │
  │                           │ ─────────────────────────→│
  │                           │                           │
  │ 建立TCP连接到服务端中转端口 │ 建立TCP连接到服务端中转端口 │
  │ ←─────────────────────────┼──────────────────────────→│
  │                           │                           │
  │         服务端绑定两个TCP连接，双向转发数据              │
  │ ←═════════════════════════╪══════════════════════════→│
```

中转特性：
- 端到端加密：数据在客户端加密，服务端只做透明转发，不解密
- 独立连接粒度：每条端口转发连接独立中转，互不影响
- 可配置限速：复用现有relay限速策略（每用户独立配置）
- 自动降级：打洞失败自动切换，对应用层完全透明

#### 3.6.6 打洞与隧道策略

**核心策略：设备上线预打洞，多连接复用隧道**

| 阶段 | 策略 | 说明 |
|------|------|------|
| 打洞时机 | 设备上线预打洞 | 设备上线后根据规则列表批量打洞，不等应用连接 |
| 隧道粒度 | 每目标设备一个隧道 | 同一源设备到同一目标设备共享一个QUIC P2P隧道 |
| 连接复用 | 多连接复用隧道 | 同一隧道上的多条TCP/UDP连接通过QUIC Stream多路分发 |

设备上线预打洞流程：
```
设备A上线
    │
    ▼
加载规则：A→B:8080, A→B:3306, A→C:80
    │
    ▼
提取目标设备：B, C
    │
    ├── 协程1：对设备B打洞 → 成功 → 建立QUIC P2P隧道B
    │   （规则A→B:8080 和 A→B:3306 复用隧道B）
    │
    └── 协程2：对设备C打洞 → 成功 → 建立QUIC P2P隧道C
    │
    ▼
所有隧道就绪，应用连接时零延迟
```

隧道生命周期管理：
```
隧道建立 → 心跳保活（15秒间隔）→ 多连接复用
    │
    ├── 心跳正常 → 继续保活
    │
    ├── 心跳超时（3次） → 标记断开 → 尝试重新打洞
    │
    ├── 空闲超时（无连接无心跳，300秒） → 关闭隧道
    │
    └── 目标设备离线 → 关闭隧道 → 标记等待
```

优点：
- 应用连接时零延迟，无需等待打洞
- 隧道复用减少打洞次数和资源消耗
- 打洞与业务分离，更稳定

缺点：
- 设备上线时有批量打洞开销（可并行优化）
- 隧道断开影响其上所有连接
- 实现复杂度较高（需要帧协议+多路分发）

#### 3.6.7 端口转发规则生命周期

```
创建规则
    │
    ▼
服务端校验（端口冲突、设备归属）
    │
    ▼
写入MySQL（status=1启用）
    │
    ▼
WebSocket推送到源设备
    │
    ▼
源设备启动本地监听（net.Listen TCP/UDP）
    │
    ▼
规则运行中（等待连接）
    │
    ├── 禁用规则 → 停止监听，已有连接保持到自然断开
    ├── 删除规则 → 停止监听，强制关闭所有连接
    ├── 源设备离线 → 自动暂停，设备上线后自动恢复
    └── 目标设备离线 → 连接时打洞失败，降级中转也失败则返回错误
```

#### 3.6.8 安全设计

- 规则归属校验：用户只能操作自己设备之间的规则
- 设备归属校验：创建规则时验证source_device_id和target_device_id都属于当前用户
- 端口冲突检测：同一源设备的同一本地端口+协议只能绑定一条规则
- QUIC通道加密：内置TLS 1.3加密，端到端加密，服务端中转不解密
- 连接数限制：每条规则最大并发连接数可配置（默认100）

#### 3.6.9 服务端配置项

```yaml
port_forward:
  enable: true
  max_rules_per_user: 50          # 每用户最大规则数
  max_conns_per_rule: 100         # 每条规则最大并发连接数
  
  # 批量打洞配置
  batch_punch:
    enabled: true                 # 启用设备上线预打洞
    max_concurrent: 5             # 最大并发打洞数（避免同时打洞太多）
    punch_timeout: 10s            # 单次打洞超时
    punch_retry: 3                # 打洞重试次数
    retry_interval: 30s           # 重试间隔
  
  # QUIC通道配置
  quic:
    max_idle_timeout: 300s          # QUIC连接空闲超时
    max_stream_per_conn: 100        # 单连接最大Stream数
    keep_alive_period: 10s          # QUIC心跳保活间隔
    handshake_timeout: 10s          # 握手超时
    max_incoming_streams: 100       # 最大并发入站流
  
  # 隧道生命周期配置
  tunnel:
    heartbeat_interval: 15s       # 应用层心跳间隔
    heartbeat_timeout: 45s        # 心跳超时（3次无响应）
    idle_timeout: 300s            # 空闲隧道超时（无连接无心跳）
    reconnect_interval: 10s       # 断线重连间隔
    max_reconnect: 5              # 最大重连次数
  
  conn_idle_timeout: 300s         # 单连接空闲超时
```

---

## 4. 数据层详细设计（MySQL + 内存缓存）

### 4.1 数据库基础规范

- 数据库名：**nlink_db**

- 字符集：utf8mb4，支持特殊备注、分组符号全兼容

- 引擎：InnoDB，支持事务、唯一约束、崩溃自动恢复，适配生产环境

- 核心字段全部建立索引：UserID、DeviceID、虚拟IP、在线状态，提速高频查询

### 4.2 核心数据表设计

```sql
-- 用户表
CREATE TABLE `nl_user` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_code` VARCHAR(32) NOT NULL COMMENT '用户全局唯一业务Code（格式: USR_ULID）',
  `email` VARCHAR(128) NOT NULL COMMENT '邮箱',
  `password_hash` VARCHAR(256) NOT NULL COMMENT '密码哈希(bcrypt)',
  `nickname` VARCHAR(64) DEFAULT '' COMMENT '昵称',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '0未激活 1正常 2禁用',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_user_code` (`user_code`),
  UNIQUE KEY `uk_email` (`email`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 用户Token表
CREATE TABLE `nl_user_token` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `token` VARCHAR(256) NOT NULL COMMENT 'Token字符串',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '0失效 1有效',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_token` (`token`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户Token表';

-- 设备主表
CREATE TABLE `nl_device` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `device_code` VARCHAR(32) NOT NULL COMMENT '设备全局唯一业务Code（格式: DEV_ULID，服务器生成，外部展示用）',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '所属用户ID',
  `device_key` VARCHAR(64) NOT NULL COMMENT '设备硬件唯一标识（客户端上报，Windows为BIOS UUID，用于去重注册）',
  `device_name` VARCHAR(128) DEFAULT '' COMMENT '设备名称（auth 时可选发送，后续心跳不更新）',
  `group_name` VARCHAR(64) DEFAULT 'default' COMMENT '分组',
  `status` TINYINT NOT NULL DEFAULT 0 COMMENT '0离线 1在线',
  `os_type` TINYINT DEFAULT NULL COMMENT '操作系统类型: 1=Windows, 2=Linux, 3=macOS, 4=Android, 5=iOS',
  `virtual_ip` VARCHAR(15) DEFAULT NULL COMMENT '虚拟内网IP（不随设备注册自动分配，需后续通过 virtual_ip_assigned 消息分配）',
  `lan_ip` VARCHAR(15) DEFAULT NULL COMMENT '局域网IP（auth 时上报，COALESCE 保护空值不覆盖已有数据）',
  `lan_subnet` VARCHAR(18) DEFAULT NULL COMMENT '内网网段',
  `public_ip` VARCHAR(15) DEFAULT NULL COMMENT '公网IP（COALESCE 保护空值不覆盖已有数据）',
  `public_port` INT DEFAULT NULL COMMENT '公网端口（COALESCE 保护空值不覆盖已有数据）',
  `nat_type` VARCHAR(32) DEFAULT NULL COMMENT 'NAT类型',
  `last_heartbeat` DATETIME DEFAULT NULL COMMENT '最后心跳时间（仅在线时由 DeviceOnline 更新）',
  `client_version` VARCHAR(32) DEFAULT '' COMMENT '客户端版本',
  `ipv6` VARCHAR(45) DEFAULT NULL COMMENT 'IPv6地址',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_device_code` (`device_code`),
  UNIQUE KEY `uk_device_key` (`device_key`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`),
  KEY `idx_heartbeat` (`last_heartbeat`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备主表';

-- IP分配表
CREATE TABLE `nl_ip_alloc` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `alloc_code` VARCHAR(32) NOT NULL COMMENT 'IP分配记录全局唯一业务Code（格式: IPO_ULID）',
  `device_id` BIGINT UNSIGNED NOT NULL COMMENT '设备ID',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
  `virtual_ip` VARCHAR(15) NOT NULL COMMENT '虚拟内网IP',
  `subnet` VARCHAR(18) NOT NULL COMMENT '所属网段',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '0已释放 1已分配',
  `bound_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '绑定时间',
  `released_at` DATETIME DEFAULT NULL COMMENT '释放时间',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_alloc_code` (`alloc_code`),
  UNIQUE KEY `uk_virtual_ip` (`virtual_ip`),
  UNIQUE KEY `uk_device_id` (`device_id`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IP分配表';

-- 服务配置表
CREATE TABLE `nl_server_config` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `config_key` VARCHAR(64) NOT NULL COMMENT '配置键',
  `config_value` TEXT NOT NULL COMMENT '配置值',
  `description` VARCHAR(256) DEFAULT '' COMMENT '描述',
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_config_key` (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='服务配置表';

-- 端口转发规则表
CREATE TABLE `nl_port_forward_rules` (
  `id` BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `rule_code` VARCHAR(32) NOT NULL COMMENT '端口转发规则全局唯一业务Code（格式: PFR_ULID）',
  `user_id` BIGINT UNSIGNED NOT NULL COMMENT '所属用户ID',
  `rule_name` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '规则名称',
  `source_device_id` BIGINT UNSIGNED NOT NULL COMMENT '源设备ID（发起转发的设备）',
  `target_device_id` BIGINT UNSIGNED NOT NULL COMMENT '目标设备ID（被访问的设备）',
  `protocol` VARCHAR(4) NOT NULL DEFAULT 'tcp' COMMENT '协议类型: tcp/udp',
  `local_port` INT UNSIGNED NOT NULL COMMENT '源设备本地监听端口',
  `target_port` INT UNSIGNED NOT NULL COMMENT '目标设备服务端口',
  `status` TINYINT NOT NULL DEFAULT 1 COMMENT '0=禁用 1=启用',
  `created_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at` DATETIME DEFAULT NULL COMMENT '软删除时间',
  UNIQUE KEY `uk_rule_code` (`rule_code`),
  UNIQUE KEY `uk_source_port` (`source_device_id`, `local_port`, `protocol`, `deleted_at`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_source_device` (`source_device_id`),
  KEY `idx_target_device` (`target_device_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='端口转发规则表';
```

### 4.3 内存缓存 sync.Map 存储设计

- 缓存Key：DeviceID 为主键索引

- 缓存Value：在线状态、公网地址、NAT类型、当前连接端口、最近心跳时间、所属UserID

- 过期策略：心跳超时自动失效清理，不占用无效内存

- 优势：并发读写安全、无锁高性能、适配高并发心跳场景，轻量化零部署

---

## 5. 并发与性能详细设计（Worker Pool落地细则）

### 5.1 Worker Pool 固定配置建议（适配云服务器）

- 默认工作协程数：20～50 个（根据云服务器配置灵活调整）

- 任务队列最大容量：1000～2000 个，削峰限流，防止瞬时洪峰击穿服务

- 单任务最大执行超时：3 秒，超时自动丢弃任务，防止协程卡死堆积

- 监控指标：实时暴露队列积压数量、活跃工作协程数、已拒绝任务数

### 5.2 性能硬性指标（设计必须达标）

- 单服务稳定承载：≥1000 台设备同时在线无卡顿

- 心跳处理延迟：≤20ms，毫秒级响应不堆积

- P2P打洞协商耗时：单次≤10秒，3次失败后中转

- 空载内存占用：≤512MB，适配主流云服务器配置

- 数据库单秒读写：≥500次，满足全网设备高频同步需求

---

## 6. 异常容错 & 自愈详细设计

- **MySQL 闪断容错**：连接失败后台无限重试，内存缓存临时兜底承接业务，数据库恢复后自动批量同步全量数据，组网全程不中断

- **网络抖动容错**：短时断连不立即标记离线，预留重试窗口期，避免批量设备无故掉线重连

- **Worker Pool 过载容错**：队列爆满直接限流，返回标准提示，保护核心服务不雪崩、不闪退

- **Docker 容器重启容错**：启动自动加载MySQL全量台账、预热缓存、重建长连接会话，业务无感快速恢复

- **恶意攻击容错**：自动封禁高频异常连接、畸形报文IP，拦截扫描攻击，保护服务端稳定运行

---

## 7. 安全设计细则

- 全信令通道加密：所有心跳、注册、打洞报文全程加密传输，杜绝明文抓包、篡改、劫持

- 中转流量密文透传：服务端无解密密钥，只转发不解密，全程不触碰用户内网隐私业务数据

- 敏感数据脱敏：设备密钥、真实端口、内网IP，不打印明文日志，不对外暴露接口

- 端口最小开放原则：仅开放必要信令+打洞端口，不额外暴露高危端口，降低攻击面

- Token安全：Token默认永久有效，用户可手动刷新，刷新后原Token立即失效

---

## 8. 部署运维设计（适配云服务器 Docker）

- 一键Docker部署：提供完整Dockerfile+启动脚本，云服务器图形化界面或直接命令行部署

- 日志外置挂载：日志目录挂载宿主机，容器删除不丢失运维日志，方便故障排查

- 容器自重启：Docker重启策略always，意外宕机、服务器重启自动拉起服务

- 零运维值守：后台静默运行，自动自愈、自动清理过期日志、自动回收无效资源

---

## 9. 后期集群扩展预留设计

- 服务完全无状态：不本地存储业务数据，所有核心数据统一归集MySQL，多节点数据完全一致

- 无缝横向扩容：后期新增服务节点，直接连接同一MySQL，无需修改业务代码

- 信令、中转可拆分：高并发场景单独扩容中转节点，分流压力，不影响核心信令调度

- 预留负载均衡对接点位：后续可直接前置负载均衡，实现节点自动择优、故障自动切换

---

## 10. 上线交付验收标准（技术侧必过）

1. 四层架构完整落地，Worker Pool全局管控所有任务，无裸协程随意创建

2. MySQL数据表自动初始化，读写事务正常，无脏数据、无IP重复冲突问题

3. 内存缓存与数据库双写同步一致，设备状态实时无误，延迟达标

4. 用户注册、邮箱验证、登录、Token刷新功能正常

5. 设备绑定上限（10台）控制有效，设备删除立即释放IP

6. NAT探测精准，按需P2P打洞，超时自动无感切换中转

7. 并发压测下CPU、内存平稳，Worker Pool无堆积、无协程泄漏

8. 全链路加密、异常自愈全部功能正常可用

9. 云服务器 Docker一键部署成功，后台常驻稳定，日志规范自动轮转

10. 预留集群扩展能力，可直接横向扩容，无需重构核心代码

> （注：文档部分内容可能由 AI 生成）
