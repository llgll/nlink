# NLink Server API Documentation

NLink 去中心化 P2P 虚拟内网 - HTTP API 接口文档

## 概述

| 项目 | 说明 |
|------|------|
| Base URL | `http://localhost:8082` |
| 认证方式 | Bearer Token (`Authorization: Bearer <token>`) |
| 数据格式 | JSON |
| Swagger UI | `http://localhost:8082/swagger/` |

---

## 通用响应格式

### 成功响应

```json
{
  "success": true,
  "data": { ... }
}
```

### 错误响应

```json
{
  "success": false,
  "error": "错误描述"
}
```

### HTTP 状态码

| 状态码 | 含义 |
|--------|------|
| 200 | 请求成功 |
| 201 | 创建成功 |
| 204 | 删除成功（无返回体） |
| 400 | 请求参数错误 |
| 401 | 未认证或 Token 无效 |
| 403 | 无权操作 |
| 404 | 资源不存在 |
| 409 | 资源冲突（如邮箱已注册） |
| 500 | 服务器内部错误 |

---

## 用户模块 `/api/user`

### 用户注册

```
POST /api/user/register
```

**请求体：**

```json
{
  "email": "user@example.com",
  "password": "your_password",
  "nickname": "显示名称"
}
```

**成功响应 (201)：**

```json
{
  "success": true,
  "token": "a1b2c3d4e5f6..."
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 400 | 缺少 email 或 password |
| 409 | 邮箱已注册 |
| 500 | 注册失败 |

---

### 用户登录

```
POST /api/user/login
```

**请求体：**

```json
{
  "email": "user@example.com",
  "password": "your_password"
}
```

**成功响应 (200)：**

```json
{
  "success": true,
  "token": "a1b2c3d4e5f6..."
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 400 | 缺少 email 或 password |
| 401 | 邮箱或密码错误 |

---

### 用户登出

```
POST /api/user/logout
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "success": true
}
```

---

### 获取用户信息

```
GET /api/user/profile
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "id": 1,
  "email": "user@example.com",
  "nickname": "显示名称",
  "status": 1
}
```

**用户状态值：**

| 值 | 说明 |
|----|------|
| 0 | 未激活 |
| 1 | 已激活 |
| 2 | 已禁用 |

---

### 刷新 Token

```
POST /api/user/refresh
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "success": true,
  "token": "new_token_here..."
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 401 | 旧 Token 无效或已过期 |

---

## 设备模块 `/api/devices`

### 获取设备列表

```
GET /api/devices
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
{
  "success": true,
  "count": 2,
  "devices": [
    {
      "id": 1,
      "device_id": "device_key_001",
      "device_name": "我的电脑",
      "virtual_ip": "10.0.0.2",
      "lan_ip": "192.168.1.100",
      "public_ip": "203.0.113.50",
      "nat_type": "restricted_cone",
      "status": "online",
      "last_seen": "2025-01-15T10:30:00Z",
      "created_at": "2025-01-01T00:00:00Z"
    },
    {
      "id": 2,
      "device_id": "device_key_002",
      "device_name": "我的手机",
      "virtual_ip": "10.0.0.3",
      "status": "offline",
      "created_at": "2025-01-05T00:00:00Z"
    }
  ]
}
```

---

### 注册设备

```
POST /api/devices
Authorization: Bearer <token>
```

**请求体：**

```json
{
  "device_name": "我的电脑",
  "device_key": "unique_device_key_001"
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| device_name | string | 是 | 设备名称 |
| device_key | string | 是 | 设备唯一标识（客户端生成） |

**成功响应 (201)：**

```json
{
  "success": true,
  "device": {
    "id": 1,
    "device_id": "unique_device_key_001",
    "device_name": "我的电脑",
    "status": "offline",
    "created_at": "2025-01-15T10:30:00Z"
  }
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 400 | 缺少 device_name 或 device_key |
| 403 | 设备数量已达上限 |

---

### 获取设备详情

```
GET /api/devices/{id}
Authorization: Bearer <token>
```

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | int64 | 设备 ID |

**成功响应 (200)：**

```json
{
  "success": true,
  "device": {
    "id": 1,
    "device_id": "device_key_001",
    "device_name": "我的电脑",
    "virtual_ip": "10.0.0.2",
    "lan_ip": "192.168.1.100",
    "public_ip": "203.0.113.50",
    "nat_type": "restricted_cone",
    "status": "online",
    "last_seen": "2025-01-15T10:30:00Z",
    "created_at": "2025-01-01T00:00:00Z"
  }
}
```

**设备状态值：**

| 值 | 说明 |
|----|------|
| `offline` | 离线 |
| `online` | 在线 |

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 403 | 非本人设备 |
| 404 | 设备不存在 |

---

### 更新设备信息

```
PUT /api/devices/{id}
Authorization: Bearer <token>
```

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | int64 | 设备 ID |

**请求体：**

```json
{
  "device_name": "新设备名称"
}
```

**成功响应 (200)：**

```json
{
  "success": true,
  "device": {
    "id": 1,
    "device_id": "device_key_001",
    "device_name": "新设备名称",
    "status": "online",
    "created_at": "2025-01-01T00:00:00Z"
  }
}
```

---

### 删除设备

```
DELETE /api/devices/{id}
Authorization: Bearer <token>
```

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | int64 | 设备 ID |

**成功响应 (200)：**

```json
{
  "success": true
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 403 | 非本人设备 |
| 404 | 设备不存在 |

---

## 端口转发模块 `/api/rules`

### 获取规则列表

```
GET /api/rules
Authorization: Bearer <token>
```

**成功响应 (200)：**

```json
[
  {
    "id": 1,
    "user_id": 1,
    "rule_name": "SSH 到办公室电脑",
    "source_device_id": 1,
    "target_device_id": 2,
    "protocol": "tcp",
    "local_port": 2222,
    "target_port": 22,
    "status": 1,
    "created_at": "2025-01-15T10:30:00Z",
    "updated_at": "2025-01-15T10:30:00Z"
  }
]
```

**规则状态值：**

| 值 | 说明 |
|----|------|
| 0 | 禁用 |
| 1 | 启用 |

---

### 创建规则

```
POST /api/rules
Authorization: Bearer <token>
```

**请求体：**

```json
{
  "rule_name": "SSH 到办公室电脑",
  "source_device_id": 1,
  "target_device_id": 2,
  "protocol": "tcp",
  "local_port": 2222,
  "target_port": 22,
  "status": 1
}
```

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| rule_name | string | 否 | 规则名称 |
| source_device_id | int64 | 是 | 源设备 ID（发起连接的设备） |
| target_device_id | int64 | 是 | 目标设备 ID（接收流量的设备） |
| protocol | string | 是 | 协议类型：`tcp` 或 `udp` |
| local_port | int | 是 | 源设备监听端口 |
| target_port | int | 是 | 目标设备转发端口 |
| status | int | 否 | 0=禁用, 1=启用 |

**成功响应 (201)：**

```json
{
  "id": 1,
  "user_id": 1,
  "rule_name": "SSH 到办公室电脑",
  "source_device_id": 1,
  "target_device_id": 2,
  "protocol": "tcp",
  "local_port": 2222,
  "target_port": 22,
  "status": 1,
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:30:00Z"
}
```

---

### 获取规则详情

```
GET /api/rules/{id}
Authorization: Bearer <token>
```

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | int64 | 规则 ID |

**成功响应 (200)：**

```json
{
  "id": 1,
  "user_id": 1,
  "rule_name": "SSH 到办公室电脑",
  "source_device_id": 1,
  "target_device_id": 2,
  "protocol": "tcp",
  "local_port": 2222,
  "target_port": 22,
  "status": 1,
  "created_at": "2025-01-15T10:30:00Z",
  "updated_at": "2025-01-15T10:30:00Z"
}
```

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 403 | 非本人规则 |
| 404 | 规则不存在 |

---

### 更新规则

```
PUT /api/rules/{id}
Authorization: Bearer <token>
```

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | int64 | 规则 ID |

**请求体：**

```json
{
  "rule_name": "更新后的规则名称",
  "source_device_id": 1,
  "target_device_id": 2,
  "protocol": "tcp",
  "local_port": 3333,
  "target_port": 3389,
  "status": 1
}
```

**成功响应 (200)：**

返回更新后的完整规则对象。

---

### 删除规则

```
DELETE /api/rules/{id}
Authorization: Bearer <token>
```

**路径参数：**

| 参数 | 类型 | 说明 |
|------|------|------|
| id | int64 | 规则 ID |

**成功响应 (204)：** 无返回体

**错误响应：**

| 状态码 | 说明 |
|--------|------|
| 403 | 非本人规则 |
| 404 | 规则不存在 |

---

## 快速开始

### 1. 注册用户

```bash
curl -X POST http://localhost:8082/api/user/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456","nickname":"测试用户"}'
```

### 2. 登录获取 Token

```bash
curl -X POST http://localhost:8082/api/user/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"123456"}'
```

### 3. 注册设备

```bash
curl -X POST http://localhost:8082/api/devices \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{"device_name":"我的电脑","device_key":"unique_key_001"}'
```

### 4. 创建端口转发规则

```bash
curl -X POST http://localhost:8082/api/rules \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your_token>" \
  -d '{
    "rule_name":"SSH 转发",
    "source_device_id":1,
    "target_device_id":2,
    "protocol":"tcp",
    "local_port":2222,
    "target_port":22,
    "status":1
  }'
```

### 5. 查看 Swagger 文档

浏览器打开：`http://localhost:8082/swagger/`
