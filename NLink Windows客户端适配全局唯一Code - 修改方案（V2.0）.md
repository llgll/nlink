# NLink Windows客户端适配全局唯一 Code - 修改方案（V2.0）

## 一、修改背景

服务端引入全局唯一 Code 机制后，API 接口和消息协议中部分标识符发生了变化。Windows客户端（含 `nlink-core` 公共库）需要同步适配，以保证与新版服务端的兼容性。

### 核心变更总结

| 维度 | 旧版 | 新版 |
|------|------|------|
| 设备业务标识 | `device_id`（数据库自增ID） | `device_code`（`DEV_ULID`格式） |
| 设备硬件标识 | `device_id`（同时充当硬件ID和业务ID） | `device_key`（仅硬件标识，Windows=BIOS UUID） |
| 用户业务标识 | 无 | `user_code`（`USR_ULID`格式） |
| 端口转发规则标识 | `rule_id` | `rule_code`（`PFR_ULID`格式） |
| API 设备路径 | `/api/devices/{id}` | `/api/devices/{code}` |
| API 规则路径 | `/api/rules/{id}` | `/api/rules/{code}` |
| API 组网路径 | `/api/mesh/devices/{id}` | `/api/mesh/devices/{code}` |

---

## 二、影响范围分析

### 2.1 不变的部分（无需修改）

| 模块 | 原因 |
|------|------|
| `deviceid_windows.go` | 上报 `device_key`（BIOS UUID），字段名不变，仅服务端数据库列名变更 |
| `route_windows.go` | 路由操作与Code无关 |
| `tun_windows.go` | TUN设备操作与Code无关 |
| `service_windows.go` | Windows服务管理与Code无关 |
| `connection/quic.go` 认证流程 | auth消息仍发送 `token` + `device_key`，auth_resp 仍返回 `device_id`(int64) + `assigned_ip` |
| `connection/heartbeat.go` | 心跳使用 `device_id`(int64) + `timestamp`，QUIC协议内部路由不涉及Code |
| `nat/` 模块 | NAT探测与Code无关 |
| `p2p/` 模块 | P2P打洞使用 `device_id`(string) 作为会话标识，不涉及Code |
| `crypto/` 模块 | 加密模块与Code无关 |
| `tun/` 模块 | 虚拟网卡与Code无关 |
| `traffic/` 模块 | 流量调度使用虚拟IP，与Code无关 |
| `storage/` 模块 | 本地存储与Code无关 |

### 2.2 需要修改的模块

| 序号 | 模块 | 文件 | 修改类型 | 优先级 |
|------|------|------|----------|--------|
| 1 | 消息协议 | `nlink-core/protocol/message.go` | 数据结构变更 | P0 |
| 2 | 设备管理 | `nlink-core/device/manager.go` | 新增 DeviceCode 字段 | P0 |
| 3 | 设备同步 | `nlink-core/device/sync.go` | 解析 device_code | P0 |
| 4 | 端口转发 | `nlink-core/portforward/manager.go` | RuleID → RuleCode | P0 |
| 5 | 内核主控 | `nlink-core/kernel/kernel.go` | 存储 deviceCode | P1 |
| 6 | 消息处理 | `nlink-core/kernel/handlers.go` | 适配新字段名 | P0 |
| 7 | CLI命令 | `nlink-client-windows/.../cli/commands.go` | 适配 Code 展示 | P1 |

---

## 三、逐文件修改详情

### 3.1 `nlink-core/protocol/message.go` — 消息协议结构体

**修改原因**: 服务端 API 响应和推送消息中的标识符字段变更。

```go
// ========== 修改前 ==========
type DeviceInfoPayload struct {
    DeviceID   string `json:"device_id"`
    DeviceName string `json:"device_name"`
    VirtualIP  string `json:"virtual_ip"`
    Status     string `json:"status"`
    NATType    string `json:"nat_type"`
    PublicIP   string `json:"public_ip"`
    PublicPort int    `json:"public_port"`
}

type PortForwardRulePayload struct {
    RuleID         string `json:"rule_id"`
    SourceDeviceID string `json:"source_device_id"`
    TargetDeviceID string `json:"target_device_id"`
    Protocol       string `json:"protocol"`
    LocalPort      int    `json:"local_port"`
    TargetPort     int    `json:"target_port"`
    Status         string `json:"status"`
}

type VirtualIPAssignedPayload struct {
    DeviceID  int64  `json:"device_id"`
    VirtualIP string `json:"virtual_ip"`
}

// ========== 修改后 ==========
type DeviceInfoPayload struct {
    DeviceCode string `json:"device_code"` // [新增] 设备业务Code
    DeviceID   string `json:"device_id"`   // [保留] 内部ID，兼容旧版
    DeviceName string `json:"device_name"`
    VirtualIP  string `json:"virtual_ip"`
    Status     string `json:"status"`
    NATType    string `json:"nat_type"`
    PublicIP   string `json:"public_ip"`
    PublicPort int    `json:"public_port"`
    LanIP      string `json:"lan_ip,omitempty"`
}

type PortForwardRulePayload struct {
    RuleCode       string `json:"rule_code"`        // [改名] rule_id → rule_code
    SourceDeviceCode string `json:"source_device_code"` // [改名] source_device_id → source_device_code
    TargetDeviceCode string `json:"target_device_code"` // [改名] target_device_id → target_device_code
    Protocol       string `json:"protocol"`
    LocalPort      int    `json:"local_port"`
    TargetPort     int    `json:"target_port"`
    Status         string `json:"status"`
}

type VirtualIPAssignedPayload struct {
    DeviceID  int64  `json:"device_id"`  // [保留] 内部ID，用于QUIC推送路由
    VirtualIP string `json:"virtual_ip"`
}
```

**影响范围**: 所有使用这些结构体的消息解析逻辑。

---

### 3.2 `nlink-core/device/manager.go` — 设备管理器

**修改原因**: 设备信息结构体新增 `DeviceCode` 字段。

```go
// ========== 修改前 ==========
type DeviceInfo struct {
    DeviceID   string `json:"device_id"`
    DeviceName string `json:"device_name"`
    VirtualIP  string `json:"virtual_ip"`
    Status     string `json:"status"`
    NATType    string `json:"nat_type"`
    PublicIP   string `json:"public_ip"`
    PublicPort int    `json:"public_port"`
    GroupName  string `json:"group_name"`
    LanIP      string `json:"lan_ip"`
}

// ========== 修改后 ==========
type DeviceInfo struct {
    DeviceCode string `json:"device_code"` // [新增] 业务Code（如 DEV_01HZXJ8K...）
    DeviceID   string `json:"device_id"`   // [保留] 内部ID（兼容旧版和QUIC协议）
    DeviceName string `json:"device_name"`
    VirtualIP  string `json:"virtual_ip"`
    Status     string `json:"status"`
    NATType    string `json:"nat_type"`
    PublicIP   string `json:"public_ip"`
    PublicPort int    `json:"public_port"`
    GroupName  string `json:"group_name"`
    LanIP      string `json:"lan_ip"`
}

// [新增] GetDeviceByCode 通过业务Code获取设备
func (m *Manager) GetDeviceByCode(deviceCode string) (*DeviceInfo, bool) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    for _, info := range m.devices {
        if info.DeviceCode == deviceCode {
            return info, true
        }
    }
    return nil, false
}
```

**设备查找策略变更**:
- 内部通信（QUIC协议、P2P会话）仍使用 `DeviceID`
- UI展示和CLI命令使用 `DeviceCode`
- 设备列表同步时优先填充 `DeviceCode`

---

### 3.3 `nlink-core/device/sync.go` — 设备列表同步

**修改原因**: 服务端推送的设备列表中新增 `device_code` 字段。

```go
// ========== 修改前 ==========
info := &DeviceInfo{
    DeviceID:   getString(deviceMap, "device_id"),
    DeviceName: getString(deviceMap, "device_name"),
    VirtualIP:  getString(deviceMap, "virtual_ip"),
    Status:     getString(deviceMap, "status"),
    ...
}

// ========== 修改后 ==========
info := &DeviceInfo{
    DeviceCode: getString(deviceMap, "device_code"), // [新增]
    DeviceID:   getString(deviceMap, "device_id"),    // [保留] 兼容
    DeviceName: getString(deviceMap, "device_name"),
    VirtualIP:  getString(deviceMap, "virtual_ip"),
    Status:     getString(deviceMap, "status"),
    NATType:    getString(deviceMap, "nat_type"),
    PublicIP:   getString(deviceMap, "public_ip"),
    PublicPort: getInt(deviceMap, "public_port"),
    LanIP:      getString(deviceMap, "lan_ip"),
}
```

**所有 HandleDeviceXxx 方法均需同步更新。**

---

### 3.4 `nlink-core/portforward/manager.go` — 端口转发管理器

**修改原因**: 规则标识符从 `rule_id` 变为 `rule_code`。

```go
// ========== 修改前 ==========
type ForwardRule struct {
    RuleID         string `json:"rule_id"`
    RuleName       string `json:"rule_name"`
    SourceDeviceID string `json:"source_device_id"`
    TargetDeviceID string `json:"target_device_id"`
    Protocol       string `json:"protocol"`
    LocalPort      int    `json:"local_port"`
    TargetPort     int    `json:"target_port"`
    Enabled        bool   `json:"enabled"`
}

// ========== 修改后 ==========
type ForwardRule struct {
    RuleCode         string `json:"rule_code"`         // [改名] RuleID → RuleCode
    RuleName         string `json:"rule_name"`
    SourceDeviceCode string `json:"source_device_code"` // [改名] 源设备Code
    TargetDeviceCode string `json:"target_device_code"` // [改名] 目标设备Code
    Protocol         string `json:"protocol"`
    LocalPort        int    `json:"local_port"`
    TargetPort       int    `json:"target_port"`
    Enabled          bool   `json:"enabled"`
}
```

**受影响的方法**:
- `AddRule()` — 改用 `RuleCode` 作为 map key
- `RemoveRule()` — 参数从 `ruleID` 改为 `ruleCode`
- `EnableRule()` / `DisableRule()` — 同上
- `GetRulesByTarget()` — 改用 `TargetDeviceCode`
- `GetUniqueTargets()` — 改用 `TargetDeviceCode`

---

### 3.5 `nlink-core/kernel/kernel.go` — 内核主控

**修改原因**: 需要存储 `deviceCode` 供 UI 和 CLI 展示。

```go
// ========== 修改前 ==========
type Kernel struct {
    deviceID  string
    ...
}

// ========== 修改后 ==========
type Kernel struct {
    deviceID   string // [保留] 内部ID（QUIC协议用）
    deviceCode string // [新增] 业务Code（展示用）
    ...
}

// [新增] DeviceCode 获取设备业务Code
func (k *Kernel) DeviceCode() string {
    k.mu.RLock()
    defer k.mu.RUnlock()
    return k.deviceCode
}
```

**启动流程变更**:
- auth_resp 中解析 `device_code`（如果服务端返回）
- 设备注册成功后设置 `deviceCode`

---

### 3.6 `nlink-core/kernel/handlers.go` — 消息处理器

**修改原因**: 适配消息中字段名变更。

#### 3.6.1 `handleDeviceList` / `handleDeviceOnline`

```go
// 修改: 解析 device_code 字段
info := &device.DeviceInfo{
    DeviceCode: getString(payload, "device_code"), // [新增]
    DeviceID:   getString(payload, "device_id"),
    DeviceName: getString(payload, "device_name"),
    ...
}
```

#### 3.6.2 `handlePortForwardSync`

```go
// ========== 修改前 ==========
rule := &portforward.ForwardRule{
    RuleID:         getString(ruleMap, "rule_id"),
    SourceDeviceID: getString(ruleMap, "source_device_id"),
    TargetDeviceID: getString(ruleMap, "target_device_id"),
    ...
}

// ========== 修改后 ==========
rule := &portforward.ForwardRule{
    RuleCode:         getString(ruleMap, "rule_code"),         // [改名]
    SourceDeviceCode: getString(ruleMap, "source_device_code"), // [改名]
    TargetDeviceCode: getString(ruleMap, "target_device_code"), // [改名]
    ...
}

if rule.RuleCode != "" {
    if rule.Enabled {
        k.portFwdMgr.AddRule(rule)
    } else {
        k.portFwdMgr.RemoveRule(rule.RuleCode) // [改名]
    }
}
```

#### 3.6.3 `handlePortForwardPunch`

```go
// 修改: 解析 source_device_code
sourceCode := getString(payload, "source_device_code")
```

---

### 3.7 `nlink-client-windows/.../cli/commands.go` — CLI 命令

**修改原因**: 用户交互层面使用 Code 替代 ID。

#### 3.7.1 `status` 命令

```go
// 新增显示 device_code
fmt.Printf("  Device Code: %s\n", orEmpty(k.DeviceCode()))
fmt.Printf("  Device ID:   %s\n", orEmpty(k.DeviceID()))
fmt.Printf("  Virtual IP:  %s\n", orEmpty(cfg.Network.VirtualIP))
```

#### 3.7.2 `devices` 命令

```go
// 设备列表展示 device_code
fmt.Printf("  %-30s %-15s %-8s %s\n", "DEVICE_CODE", "VIRTUAL_IP", "STATUS", "NAME")
for _, dev := range devices {
    fmt.Printf("  %-30s %-15s %-8s %s\n",
        dev.DeviceCode, dev.VirtualIP, dev.Status, dev.DeviceName)
}
```

#### 3.7.3 `portforward add` 命令

```go
// --target 参数改为接受 device_code（而非 device_id）
addCmd.Flags().StringVar(&targetCode, "target", "", "Target device code (e.g. DEV_01HZXJ...) (required)")
```

#### 3.7.4 `portforward remove` 命令

```go
// 参数从 rule_id 改为 rule_code
Use:   "remove <RULE_CODE>",
Short: "Remove port forward rule by rule code",
```

#### 3.7.5 `portforward list` 命令

```go
// 展示 rule_code
fmt.Printf("  %-30s %-15s:%-6d -> %-15s:%-6d %-6s\n",
    rule.RuleCode, "localhost", rule.LocalPort,
    rule.TargetDeviceCode, rule.TargetPort, rule.Protocol)
```

---

## 四、服务端 API 响应变更对照

### 4.1 用户相关

| 接口 | 变更 |
|------|------|
| `GET /api/user/profile` | 响应新增 `user_code` 字段 |

### 4.2 设备相关

| 接口 | 变更 |
|------|------|
| `GET /api/devices` | 响应中设备对象新增 `device_code`，移除顶层 `id` |
| `GET /api/devices/{code}` | 路径参数从 `{id}` 改为 `{code}` |
| `PUT /api/devices/{code}` | 路径参数从 `{id}` 改为 `{code}` |
| `DELETE /api/devices/{code}` | 路径参数从 `{id}` 改为 `{code}` |
| `POST /api/devices` | 响应中设备对象新增 `device_code` |

### 4.3 组网相关

| 接口 | 变更 |
|------|------|
| `GET /api/mesh/devices` | 响应中设备对象使用 `device_code` |
| `POST /api/mesh/devices` | 请求体中 `device_code` 替代 `id` |
| `PATCH /api/mesh/devices/{code}` | 路径参数从 `{id}` 改为 `{code}` |
| `DELETE /api/mesh/devices/{code}` | 路径参数从 `{id}` 改为 `{code}` |

### 4.4 端口转发相关

| 接口 | 变更 |
|------|------|
| `GET /api/rules` | 响应中规则对象新增 `rule_code` |
| `POST /api/rules` | 响应中规则对象新增 `rule_code` |
| `GET /api/rules/{code}` | 路径参数从 `{id}` 改为 `{code}` |
| `PUT /api/rules/{code}` | 路径参数从 `{id}` 改为 `{code}` |
| `DELETE /api/rules/{code}` | 路径参数从 `{id}` 改为 `{code}` |

---

## 五、QUIC 消息协议变更对照

| 消息类型 | 变更 |
|----------|------|
| `auth` | 不变，仍发送 `token` + `device_key` |
| `auth_resp` | 不变，仍返回 `device_id`(int64) + `assigned_ip` |
| `heartbeat` | 不变，仍使用 `device_id`(int64) |
| `heartbeat_resp` | 不变 |
| `device_list` / `device_list_resp` | 推送内容新增 `device_code` 字段 |
| `device_online` | 推送内容新增 `device_code` 字段 |
| `device_offline` | 推送内容使用 `device_code`（或保留 `device_id` 兼容） |
| `virtual_ip_assigned` | 不变，仍使用 `device_id`(int64) |
| `rule_list` / `rule_list_resp` | 推送内容使用 `rule_code` 替代 `rule_id` |
| `rule_create` / `rule_create_resp` | 同上 |
| `rule_delete` / `rule_delete_resp` | 同上 |
| `punch_*` 系列 | 不变，仍使用内部 `device_id` |

**关键设计决策**: QUIC 协议内部路由（心跳、打洞、中转）继续使用 `device_id`(int64)，仅业务展示层使用 `device_code`。

---

## 六、修改文件清单

| 序号 | 文件路径 | 修改类型 | 说明 |
|------|----------|----------|------|
| 1 | `nlink-core/protocol/message.go` | 修改 | 新增/改名字段 |
| 2 | `nlink-core/device/manager.go` | 修改 | 新增 DeviceCode、GetDeviceByCode |
| 3 | `nlink-core/device/sync.go` | 修改 | 解析 device_code |
| 4 | `nlink-core/portforward/manager.go` | 修改 | RuleID→RuleCode、DeviceID→DeviceCode |
| 5 | `nlink-core/kernel/kernel.go` | 修改 | 新增 deviceCode 字段 |
| 6 | `nlink-core/kernel/handlers.go` | 修改 | 适配新字段名 |
| 7 | `nlink-client-windows/.../cli/commands.go` | 修改 | CLI 展示适配 Code |

**共 7 个文件需要修改，0 个新增文件。**

---

## 七、兼容性策略

### 7.1 向后兼容

- 客户端同时解析 `device_code` 和 `device_id`，优先使用 `device_code`
- 如果服务端未返回 `device_code`（旧版服务端），回退到使用 `device_id`
- `DeviceInfo` 中两个字段并存，确保新旧版本客户端均可工作

### 7.2 灰度升级建议

1. 先升级服务端（部署新版含Code支持）
2. 运行数据迁移脚本（`migration_code.sql` 或 `migration_code.go`）
3. 升级 Windows 客户端
4. 验证功能正常后，再升级其他平台客户端

---

## 八、测试要点

| 测试项 | 验证内容 |
|--------|----------|
| 设备注册 | auth_resp 中能获取 device_id，设备列表中能看到 device_code |
| 设备列表 | `nlink.exe devices` 命令正确显示 device_code |
| 端口转发创建 | `nlink.exe pf add --target DEV_xxx` 使用 device_code |
| 端口转发删除 | `nlink.exe pf remove PFR_xxx` 使用 rule_code |
| 端口转发列表 | `nlink.exe pf list` 显示 rule_code |
| 状态显示 | `nlink.exe status` 显示 device_code |
| 设备上下线 | 推送消息正确携带 device_code |
| P2P 打洞 | 仍使用 device_id 内部通信，不受影响 |
| 重连恢复 | 重连后 device_code 正确保留 |
