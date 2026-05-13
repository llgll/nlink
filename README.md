
<p align="center">
  <h1 align="center">NLink</h1>
  <p align="center">去中心化 P2P 虚拟内网系统</p>
  <p align="center">
    <strong>Decentralized P2P Virtual Private Network System</strong>
  </p>
  <p align="center">
    <img src="https://img.shields.io/badge/Go-1.22+-00ADD8?style=flat&logo=go" alt="Go">
    <img src="https://img.shields.io/badge/Vue.js-3.4-4FC08D?style=flat&logo=vue.js" alt="Vue.js">
    <img src="https://img.shields.io/badge/QUIC-✓-purple" alt="QUIC">
    <img src="https://img.shields.io/badge/license-MIT-blue" alt="License">
  </p>
</p>

---

## 目录

- [项目简介](#项目简介)
- [核心特性](#核心特性)
- [系统架构](#系统架构)
- [项目结构](#项目结构)
- [技术栈](#技术栈)
- [快速开始](#快速开始)
  - [服务端部署](#服务端部署)
  - [客户端使用](#客户端使用)
- [API 概览](#api-概览)
- [通信协议](#通信协议)
- [配置说明](#配置说明)
- [构建部署](#构建部署)
- [路线图](#路线图)
- [许可证](#许可证)

---

## 项目简介

**NLink** 是一个去中心化的 P2P 虚拟内网系统，旨在让分布在不同网络环境中的设备能够像在同一个局域网中一样直接通信。它通过 NAT 穿透（打洞）技术建立设备之间的直连通道，当直连不可达时自动降级为中继转发，确保连接的可靠性。

与传统 VPN 方案不同，NLink 采用 **中心化信令 + 去中心化数据传输** 的混合架构：

- **信令服务**（nlink-server）仅负责设备发现、认证和连接协调，不转发业务数据
- **P2P 直连** 建立后，数据直接在设备间传输，无需经过服务器中转
- 仅在 NAT 穿透失败时，通过服务器进行 **中继转发** 作为降级方案

---

## 核心特性

| 特性 | 描述 |
|------|------|
| 🚀 **P2P 直连** | 基于 NAT 穿透技术建立设备间直连通道，延迟低、带宽高 |
| 🔒 **端到端加密** | 所有 P2P 通信使用设备密钥进行加密，服务器无法解密 |
| 📡 **QUIC 信令** | 基于 QUIC 协议的可靠信令传输，抗丢包、低延迟 |
| 🔄 **智能降级** | P2P 打洞失败时自动切换为中继转发，确保业务不中断 |
| 🧩 **虚拟组网** | 为每个设备分配虚拟 IP（10.0.0.0/24），构建虚拟局域网 |
| 🔌 **端口转发** | 支持跨设备的 TCP/UDP 端口转发，轻松暴露内网服务 |
| 📊 **实时监控** | 设备在线状态、流量统计、连接质量实时可见 |
| 🌐 **Web 管理 UI** | 基于 Vue 3 的现代化管理界面，支持设备、规则、组网管理 |
| 📱 **多平台支持** | Windows / Linux / Android / iOS / Web 全平台覆盖 |

---

## 系统架构

```
┌─────────────────────────────────────────────────────────────────┐
│                        NLink 系统架构                             │
└─────────────────────────────────────────────────────────────────┘

                          ┌─────────────────────┐
                          │   nlink-server       │
                          │  (信令 + 管理服务)    │
                          │                     │
                          │  ┌───────────────┐  │
                          │  │ QUIC 信令服务   │──┼── 设备认证、P2P 协商
                          │  │ (UDP :8080)   │  │    心跳维护、消息广播
                          │  └───────────────┘  │
                          │  ┌───────────────┐  │
                          │  │ HTTP API 服务   │──┼── RESTful API
                          │  │ (TCP :8082)    │  │    设备/用户/规则管理
                          │  └───────────────┘  │
                          │  ┌───────────────┐  │
                          │  │   MySQL 数据库  │  │  持久化存储
                          │  └───────────────┘  │
                          └─────────┬───────────┘
                                    │
              ┌─────────────────────┼─────────────────────┐
              │                     │                     │
        ┌─────▼──────┐       ┌─────▼──────┐       ┌─────▼──────┐
        │  Device A   │       │  Device B   │       │  Device C   │
        │  (客户端)    │       │  (客户端)    │       │  (客户端)    │
        └─────┬──────┘       └─────┬──────┘       └─────┬──────┘
              │                     │                     │
              │◄───────────────────►│                     │
              │    P2P 直连通道      │                     │
              │                     │◄───────────────────►│
              │                     │    P2P 直连通道      │
              │◄─────────────────────────────────────────►│
              │              P2P 直连通道                   │
              │                     │                     │
              │                     │                     │
              │◄─────────────────────────────────────────►│
              │        中继转发通道（P2P 失败时降级）        │
              └─────────────────────────────────────────────┘
```

### 核心流程

1. **设备认证** — 客户端通过 QUIC 连接服务器，使用 JWT Token 进行身份认证
2. **设备发现** — 服务器广播设备上下线事件，客户端维护在线设备列表
3. **虚拟 IP 分配** — 认证成功后，服务器从 10.0.0.0/24 子网分配虚拟 IP
4. **P2P 打洞** — 需要通信时，服务器协调两端的 NAT 穿透（支持多种 NAT 类型）
5. **端口转发** — 用户创建转发规则，触发设备间 P2P 或中继连接
6. **心跳维护** — 客户端定期发送心跳，超时自动标记设备离线

---

## 项目结构

```
NLink/
├── nlink-server/                        # 服务端（Go）
│   ├── cmd/server/main.go               # 服务端入口
│   ├── internal/
│   │   ├── cache/                       # 内存缓存（设备在线状态等）
│   │   ├── controller/                  # HTTP API 控制器
│   │   │   ├── device_handler.go        # 设备管理接口
│   │   │   ├── user_handler.go          # 用户管理接口
│   │   │   ├── portforward_handler.go   # 端口转发规则接口
│   │   │   └── mesh_handler.go          # 组网管理接口
│   │   ├── domain/                      # 领域模型
│   │   │   ├── device.go                # 设备模型
│   │   │   ├── portforward.go           # 端口转发规则模型
│   │   │   └── user.go                  # 用户模型
│   │   ├── network/
│   │   │   ├── protocol/                # 通信协议定义
│   │   │   │   ├── message.go           # 消息类型与结构
│   │   │   │   ├── codec.go             # 消息编解码
│   │   │   │   ├── frame.go             # 帧封装
│   │   │   │   └── crypto.go            # 加密模块
│   │   │   └── quic/                    # QUIC 信令服务
│   │   │       ├── server.go            # QUIC 服务器
│   │   │       ├── connection.go        # 连接管理
│   │   │       └── handler.go           # 消息处理
│   │   ├── repository/                  # 数据持久层（MySQL）
│   │   │   ├── user_repo.go
│   │   │   ├── device_repo.go
│   │   │   ├── token_repo.go
│   │   │   └── portforward_repo.go
│   │   ├── service/                     # 业务逻辑层
│   │   │   ├── user/                    # 用户服务（认证、密码等）
│   │   │   ├── device/                  # 设备管理（上下线、状态等）
│   │   │   ├── ip/                      # 虚拟 IP 分配与回收
│   │   │   ├── nat/                     # NAT 类型检测与策略选择
│   │   │   ├── p2p/                     # P2P 信令与会话管理
│   │   │   ├── portforward/             # 端口转发（打洞、隧道）
│   │   │   ├── relay/                   # 中继转发服务
│   │   │   └── monitor/                 # 监控与告警
│   │   └── workerpool/                  # 工作池（异步任务处理）
│   ├── middleware/                      # HTTP 中间件（认证等）
│   ├── router/                          # HTTP 路由注册
│   ├── pkg/utils/                       # 通用工具
│   ├── configs/config.yaml              # 服务端配置文件
│   ├── docker/                          # Docker 部署文件
│   ├── scripts/                         # 运维脚本
│   ├── certs/                           # TLS 证书
│   └── api/swagger/                     # Swagger API 文档
│
├── nlink-client/                        # 客户端
│   ├── nlink-core/                      # 核心库（Go）
│   │   ├── kernel/                      # 内核主控（连接状态机）
│   │   ├── config/                      # 配置加载
│   │   ├── connection/                  # 连接管理
│   │   ├── crypto/                      # 加密模块
│   │   ├── device/                      # 设备信息
│   │   ├── event/                       # 事件系统
│   │   ├── http/                        # HTTP 客户端
│   │   ├── logger/                      # 日志
│   │   ├── nat/                         # NAT 穿透
│   │   ├── p2p/                         # P2P 通信
│   │   ├── platform/                    # 平台适配
│   │   ├── portforward/                 # 端口转发客户端
│   │   ├── protocol/                    # 协议编解码
│   │   ├── storage/                     # 本地存储（BadgerDB/bbolt）
│   │   ├── traffic/                     # 流量统计
│   │   ├── tun/                         # TUN 虚拟网卡
│   │   └── utils/                       # 工具函数
│   │
│   ├── nlink-client-windows/            # Windows 客户端（Go）
│   │   ├── cmd/                         # 命令行入口
│   │   ├── internal/                    # Windows 平台实现
│   │   └── bin/                         # 构建产物
│   │
│   ├── nlink-client-web/                # Web 管理界面（Vue 3 + Pinia）
│   │   ├── src/
│   │   │   ├── views/                   # 页面视图
│   │   │   │   ├── LoginView.vue        # 登录页
│   │   │   │   ├── MainLayout.vue       # 主布局
│   │   │   │   ├── DeviceList.vue       # 设备列表
│   │   │   │   ├── MeshNetwork.vue      # 组网视图
│   │   │   │   ├── PortForward.vue      # 端口转发
│   │   │   │   └── Profile.vue          # 个人中心
│   │   │   ├── components/              # 组件
│   │   │   ├── stores/                  # Pinia 状态管理
│   │   │   ├── api/                     # API 请求
│   │   │   └── router/                  # 路由配置
│   │   ├── package.json                 # 依赖管理
│   │   └── vite.config.js               # 构建配置
│   │
│   ├── nlink-client-android/            # Android 客户端
│   ├── nlink-client-ios/                # iOS 客户端
│   └── nlink-client-linux/              # Linux 客户端
│
├── Makefile                             # 构建脚本
└── docs/                                # 设计文档
    ├── NLink 去中心化P2P虚拟内网系统 - 完整版功能需求文档（V1.0）.md
    ├── NLink 服务端架构设计文档（V1.0）.md
    ├── NLink 客户端架构设计文档（V1.0）.md
    └── ...
```

---

## 技术栈

### 服务端 (nlink-server)

| 技术 | 用途 |
|------|------|
| **Go 1.22+** | 开发语言 |
| **quic-go** | QUIC 协议实现，用于客户端信令通信 |
| **MySQL** | 数据持久化（用户、设备、规则） |
| **JWT** | 用户认证令牌 |
| **Viper** | 配置管理 |
| **Zap** | 高性能结构化日志 |
| **Swaggo** | Swagger API 文档生成 |
| **Prometheus** | 运行指标采集 |
| **ULID** | 全局唯一业务编码生成 |

### 客户端核心 (nlink-core)

| 技术 | 用途 |
|------|------|
| **Go 1.23+** | 开发语言 |
| **BadgerDB** / **bbolt** | 嵌入式本地存储 |
| **quic-go** | QUIC 协议客户端 |
| **Gorilla WebSocket** | WebSocket 通信 |
| **TUN 设备** | 虚拟网卡实现 |
| **STUN** | NAT 类型检测 |

### Web 管理界面 (nlink-client-web)

| 技术 | 用途 |
|------|------|
| **Vue 3** | 前端框架（Composition API） |
| **Vite 6** | 构建工具 |
| **Pinia 3** | 状态管理 |
| **Vue Router 4** | 路由管理 |
| **Axios** | HTTP 请求 |
| **Tailwind CSS 4** | 样式框架 |
| **Dexie.js** | IndexedDB 封装（本地缓存） |
| **Lucide Icons** | 图标库 |

---

## 快速开始

### 服务端部署

#### 前置要求

- Go 1.22+
- MySQL 8.0+
- 开放端口：UDP 8080（QUIC 信令）、TCP 8082（HTTP API）

#### 1. 克隆项目

```bash
git clone https://github.com/nlink/nlink.git
cd nlink/nlink-server
```

#### 2. 配置数据库

创建 MySQL 数据库并执行建表脚本（位于 `scripts/` 目录下）：

```bash
mysql -u root -p -e "CREATE DATABASE nlink CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p nlink < scripts/init.sql
```

#### 3. 修改配置

编辑 `configs/config.yaml`，配置数据库连接信息：

```yaml
database:
  host: "127.0.0.1"
  port: 3306
  database: "nlink"
  username: "nlink"
  password: "your_password"
```

#### 4. 启动服务

```bash
# 方式一：直接运行
go run cmd/server/main.go -config configs/config.yaml

# 方式二：编译后运行
go build -o bin/nlink-server cmd/server/main.go
./bin/nlink-server -config configs/config.yaml

# 方式三：Docker 部署
docker-compose -f docker/docker-compose.yml up -d
```

#### 5. 验证服务

```bash
# 访问 Swagger API 文档
curl http://localhost:8082/swagger/index.html

# 用户注册
curl -X POST http://localhost:8082/api/user/register \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your_password","email":"admin@example.com"}'

# 用户登录（获取 Token）
curl -X POST http://localhost:8082/api/user/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your_password"}'
```

### 客户端使用

#### Web 管理界面

```bash
cd nlink-client/nlink-client-web
npm install
npm run dev
# 访问 http://localhost:5173
```

#### Windows 客户端

```bash
cd nlink-client/nlink-client-windows
go build -o bin/nlink-client.exe cmd/nlink-client/main.go
./bin/nlink-client.exe
```

#### 核心库集成

```go
import "github.com/nlink/core"

// 创建内核实例
nk := core.NewKernel(config, logger)

// 启动连接
if err := nk.Start(); err != nil {
    log.Fatal(err)
}
defer nk.Stop()

// 监听状态变化
nk.OnStateChange(func(state kernel.ConnState) {
    log.Printf("Connection state: %s", state)
})
```

---

## API 概览

服务端 HTTP API 提供以下功能（完整文档见 `/swagger/index.html`）：

### 用户管理

| 方法 | 路径 | 说明 |
|------|------|------|
| `POST` | `/api/user/register` | 用户注册 |
| `POST` | `/api/user/login` | 用户登录（获取 Token） |
| `POST` | `/api/user/logout` | 退出登录 |
| `GET` | `/api/user/profile` | 获取用户信息 |
| `POST` | `/api/user/refresh` | 刷新 Token |

### 设备管理

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/devices` | 获取设备列表 |
| `POST` | `/api/devices` | 注册设备 |
| `GET` | `/api/devices/{code}` | 获取设备详情 |
| `PUT` | `/api/devices/{code}` | 更新设备信息 |
| `DELETE` | `/api/devices/{code}` | 删除设备 |

### 端口转发规则

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/rules` | 获取转发规则列表 |
| `POST` | `/api/rules` | 创建转发规则 |
| `GET` | `/api/rules/{code}` | 获取规则详情 |
| `PUT` | `/api/rules/{code}` | 更新转发规则 |
| `DELETE` | `/api/rules/{code}` | 删除转发规则 |

### 组网管理

| 方法 | 路径 | 说明 |
|------|------|------|
| `GET` | `/api/mesh/devices` | 获取组网设备列表 |
| `POST` | `/api/mesh/devices` | 分配虚拟 IP |
| `PATCH` | `/api/mesh/devices/{code}` | 更新虚拟 IP |
| `DELETE` | `/api/mesh/devices/{code}` | 释放虚拟 IP |

---

## 通信协议

NLink 使用自定义的二进制协议在 QUIC 流上进行信令通信，所有消息以 JSON 格式传输。

### 消息信封

```json
{
  "type": "auth",
  "request_id": "ulid_string",
  "device_id": 1001,
  "device_code": "DEV_ULID",
  "payload": { ... }
}
```

### 消息类型

| 消息类型 | 方向 | 说明 |
|----------|------|------|
| `auth` / `auth_resp` | 双向 | 设备认证 |
| `heartbeat` / `heartbeat_resp` | 双向 | 心跳保活 |
| `device_online` / `device_offline` | 服务器→客户端 | 设备上下线广播 |
| `device_list` / `device_list_resp` | 双向 | 设备列表同步 |
| `virtual_ip_assigned` | 服务器→客户端 | 虚拟 IP 分配通知 |
| `mesh_device_joined` / `mesh_device_left` | 服务器→客户端 | 组网设备变更通知 |
| `punch_request` / `punch_offer` / `punch_answer` / `punch_result` | 双向 | P2P 打洞协商 |
| `rule_create` / `rule_delete` / `rule_list` | 客户端→服务器 | 端口转发规则同步 |
| `portforward_rule_added` / `portforward_rule_deleted` | 服务器→客户端 | 规则变更通知 |

### NAT 穿透策略

| NAT 类型组合 | 策略 | 成功率 |
|-------------|------|--------|
| Cone ↔ Cone | 直接打洞 | 高 |
| Cone ↔ Symmetric | 端口预测打洞 | 中 |
| Symmetric ↔ Symmetric | 中继转发 | 低 |

---

## 配置说明

### 服务端配置 (`configs/config.yaml`)

```yaml
server:
  name: "nlink-server"          # 服务名称
  version: "1.0.0"              # 版本号
  http_port: 8082               # HTTP API 端口

network:
  quic_port: 8080               # QUIC 信令端口（UDP）
  idle_timeout: 60s             # 空闲超时
  max_connections: 2000         # 最大连接数
  tls:
    cert_file: "./certs/server.crt"
    key_file: "./certs/server.key"

database:
  driver: "mysql"               # 数据库驱动
  host: "127.0.0.1"             # 数据库地址
  port: 3306                    # 数据库端口
  database: "nlink"             # 数据库名
  username: "nlink"             # 用户名
  password: ""                  # 密码
  max_open_conns: 50            # 最大连接数
  max_idle_conns: 20            # 最大空闲连接数
  conn_max_lifetime: 300s       # 连接最大存活时间

cache:
  heartbeat_timeout: 9s         # 心跳超时时间
  ip_recycle_interval: 30m      # 虚拟 IP 回收间隔

port_forward:
  enable: true                  # 是否启用端口转发
  max_rules_per_user: 50        # 每用户最大规则数
  max_conns_per_rule: 100       # 每规则最大连接数
  batch_punch:
    enabled: true               # 是否启用批量打洞
    max_concurrent: 5           # 最大并发打洞数
    punch_timeout: 10s          # 打洞超时
    punch_retry: 3              # 打洞重试次数
  tunnel:
    heartbeat_interval: 15s     # 隧道心跳间隔
    heartbeat_timeout: 45s      # 隧道心跳超时
    idle_timeout: 300s          # 隧道空闲超时

relay:
  enable: true                  # 是否启用中继转发
  bandwidth_limit: "10Mbps"     # 带宽限制
  limit_per_user: true          # 是否限制每用户带宽

log:
  level: "info"                 # 日志级别
  output: "./logs/server.log"   # 日志输出路径
  max_size: 100                 # 日志最大大小（MB）
  max_backups: 10               # 最大备份数
  max_age: 30                   # 日志保留天数
  compress: true                # 是否压缩旧日志
```

---

## 构建部署

### 服务端

```bash
# 构建二进制
make build

# Docker 构建
make docker-build

# Docker 部署
make docker-up

# 运行测试
make test
make test-integration

# 代码检查
make lint
make fmt
```

### Web 管理界面

```bash
# 开发模式
cd nlink-client/nlink-client-web
npm run dev

# 生产构建
npm run build
# 构建产物在 dist/ 目录
```

### Docker Compose 部署

```yaml
# docker/docker-compose.yml
version: "3.8"
services:
  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root_password
      MYSQL_DATABASE: nlink
      MYSQL_USER: nlink
      MYSQL_PASSWORD: nlink_password
    volumes:
      - mysql_data:/var/lib/mysql
      - ./scripts/init.sql:/docker-entrypoint-initdb.d/init.sql

  nlink-server:
    build: .
    ports:
      - "8080:8080/udp"   # QUIC 信令
      - "8082:8082/tcp"   # HTTP API
    depends_on:
      - mysql
    volumes:
      - ./configs:/app/configs
      - ./certs:/app/certs
      - ./logs:/app/logs

volumes:
  mysql_data:
```

---

## 路线图

- [x] 基础 QUIC 信令服务
- [x] 用户认证与设备管理
- [x] 端口转发规则管理
- [x] 虚拟 IP 分配（10.0.0.0/24 组网）
- [x] Web 管理界面
- [x] NAT 类型检测与穿透策略
- [x] P2P 打洞信令交换
- [x] 中继转发降级
- [x] 设备心跳与离线检测
- [ ] 端到端加密通信
- [ ] 多用户空间隔离
- [ ] 流量统计与图表展示
- [ ] 公网 STUN/TURN 服务集成
- [ ] 完整的 Android/iOS 客户端
- [ ] 分布式信令集群
- [ ] WebRTC 支持
- [ ] 服务网格（Service Mesh）集成

---

## 许可证

[MIT License](LICENSE)

Copyright (c) 2024 NLink

---

## 贡献

欢迎提交 Issue 和 Pull Request 来帮助改进 NLink！

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'feat: add amazing feature'`)
4. 推送到远程 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

---

<p align="center">
  <strong>NLink</strong> — 让设备互联更简单
</p>
