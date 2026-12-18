---
title: 'MVC开发实例'
slug: '/examples/practices/mvc-demo-chat'
description: '基于 GoFrame v2.10.6 MVC 模式构建的实时聊天室全栈示例应用，全面演示使用 gorilla/websocket 升级 WebSocket 双向实时通信、通过泛型并发安全容器 gmap.KVMap 管理在线连接与用户列表广播、服务端会话持久化、HTML 模板引擎条件渲染、昵称唯一性校验、XSS 安全消毒以及基于缓存 TTL 的消息发送限流，适合学习 GoFrame 全栈 Web 开发与实时交互架构实践。'
keywords: [GoFrame, MVC模式, WebSocket, gorilla/websocket, gmap.KVMap, 泛型容器, 实时聊天, 会话管理, 模板引擎, HTML渲染, 消息广播, 昵称验证, 限流, 消息节流, 并发安全, 缓存管理, 前后端集成, 全栈应用, Go Web框架, 实时通信]
hide_title: true
---

# MVC开发示例

## 简介

`mvc-demo-chat` 是一个展示 `GoFrame MVC`（`Model-View-Controller`）模式实现的实时聊天应用，结合 `github.com/gorilla/websocket` 实现 `WebSocket` 双向实时通信，并使用泛型并发安全容器 `gmap.KVMap` 管理在线用户连接。它提供了完整的聊天室体验，包括昵称唯一性验证、实时消息广播、用户列表管理和消息发送限流等功能，展示了如何使用 `GoFrame` 的模板引擎、会话管理和 `WebSocket` 构建交互式全栈 `Web` 应用。

## 项目结构

```text
mvc-demo-chat/
├── api/                         # API接口定义
│   └── v1/
│       └── chat.go              # 聊天API定义
├── hack/                        # 开发工具配置
│   └── config.yaml              # CLI工具配置
├── internal/                    # 内部实现
│   ├── cmd/
│   │   └── cmd.go               # 服务器初始化和路由
│   ├── consts/
│   │   ├── consts.go            # 通用常量
│   │   └── consts_chat.go       # 聊天专用常量
│   ├── controller/
│   │   └── chat.go              # 聊天控制器及WebSocket逻辑
│   └── model/
│       └── chat.go              # 聊天消息模型
├── manifest/                    # 交付清单
│   ├── config/
│   │   └── config.yaml          # 服务器和日志配置
│   ├── deploy/                  # 部署配置
│   └── docker/                  # Docker配置
├── resource/                    # 静态资源和模板
│   ├── public/                  # 静态文件（CSS、JavaScript、图片）
│   │   ├── plugin/              # 前端插件
│   │   └── resource/            # 静态资源
│   └── template/                # HTML模板
│       └── chat/
│           ├── include/         # 局部模板
│           └── index.html       # 主页模板
├── main.go                      # 应用程序入口
├── Makefile                     # 构建自动化脚本
└── go.mod                       # Go模块定义
```

## 特性

- **实时 `WebSocket` 通信**：基于 `github.com/gorilla/websocket` 实现全双工实时消息传递
- **`MVC` 架构**：使用 `Model-View-Controller` 模式清晰分离关注点
- **会话管理**：基于 `Session` 实现用户昵称持久化
- **模板渲染**：服务端 `HTML` 模板渲染与动态内容切换
- **昵称唯一性验证**：确保聊天室内无重复昵称
- **用户列表广播**：用户加入或离开时实时向全体客户端广播在线列表
- **消息限流**：`1` 秒速率限制防止消息刷屏
- **并发安全泛型集合**：使用 `gmap.KVMap[*websocket.Conn, string]` 与 `gset.StrSet` 实现类型安全的并发管理
- **`HTML` 消毒**：通过 `HTML` 实体编码防止 `XSS` 攻击
- **错误处理**：为参数验证和速率限制提供友好的错误提示
- **`OpenAPI` 文档**：自动生成 `OpenAPI` 规范文档和 `Swagger UI`
- **静态文件服务**：从 `resource/public` 提供前端静态资源

## 要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本

## 安装

```bash
cd /path/to/examples/practices/mvc-demo-chat
go mod tidy
```

## 使用

**启动服务：**

```bash
go run main.go
```

服务将在 `http://localhost:8199` 启动。

**访问应用：**

- 聊天应用：`http://localhost:8199/chat`
- `Swagger UI`：`http://localhost:8199/swagger`
- `OpenAPI` 规范：`http://localhost:8199/api.json`

## 工作原理

### 用户流程

1. **输入昵称**：用户首先输入唯一昵称（必填，最多 `21` 个字符）
2. **加入聊天**：验证通过后，用户进入聊天室并自动建立 `WebSocket` 连接
3. **发送消息**：用户可以发送聊天消息，具备 `1` 秒间隔限流
4. **实时更新**：所有在线用户即时看到新消息与在线用户列表变化
5. **离开聊天**：关闭浏览器标签页断开连接后，服务端自动移除该用户并广播最新列表

### 消息类型

应用处理三种类型的消息：

- **`send`**：用户发送的常规聊天消息
- **`list`**：有人加入或离开时的在线用户列表更新
- **`error`**：消息格式错误或触发速率限制时的错误消息

### 会话管理

用户昵称与临时状态存储在 `Session` 中：

- `ChatName`：验证通过后的确认昵称
- `ChatNameTemp`：验证期间暂存的临时昵称
- `ChatNameError`：昵称校验失败时的错误消息

## API参考

### GET /chat

显示聊天主页。如果用户未设置昵称则渲染昵称输入表单，否则渲染聊天界面。

```bash
curl http://localhost:8199/chat
```

### POST /chat/name

设置用户昵称，验证必填、唯一性和长度（最多 `21` 个字符）。

**请求：**

```bash
curl -X POST http://localhost:8199/chat/name \
  -H "Content-Type: application/json" \
  -d '{
    "name": "john"
  }'
```

**验证规则：**

- 必填字段
- 最多 `21` 个字符
- 必须唯一（未被其他在线用户占用）

**重复时的响应：**

```json
{
  "code": 51,
  "message": "Nickname \"john\" is already token by others",
  "data": null
}
```

### GET /chat/websocket

将 `HTTP` 请求升级为 `WebSocket` 连接，用于实时聊天通信。

**WebSocket URL：**

```text
ws://localhost:8199/chat/websocket
```

**消息格式：**

```json
{
  "type": "send",
  "data": "大家好！",
  "name": "john"
}
```

**服务器响应（广播给所有用户）：**

```json
{
  "type": "send",
  "data": "大家好！",
  "name": "john"
}
```

**用户列表更新：**

```json
{
  "type": "list",
  "data": ["alice", "bob", "john"],
  "name": ""
}
```

**错误响应（速率限制）：**

```json
{
  "type": "error",
  "data": "Message sending too frequently, why not a rest first",
  "name": ""
}
```

## 实现细节

### 控制器架构

`hChat` 控制器使用泛型容器 `gmap.KVMap[*websocket.Conn, string]` 与 `gset.StrSet` 管理在线用户与昵称：

```go
var (
    Chat = hChat{
        Users: gmap.NewKVMap[*websocket.Conn, string](true),
        Names: gset.NewStrSet(true),
    }

    wsUpgrader = websocket.Upgrader{
        // 开发环境允许任意来源，生产环境请实现严格的 Origin 校验
        CheckOrigin: func(r *http.Request) bool {
            return true
        },
    }
)

type hChat struct {
    Users *gmap.KVMap[*websocket.Conn, string] // 聊天中的所有用户（WebSocket 连接 -> 昵称）
    Names *gset.StrSet                         // 所有在线昵称，用于唯一性检查
}
```

**关键特性：**

- **并发安全泛型集合**：使用 `gmap.KVMap[*websocket.Conn, string]` 和 `gset.StrSet` 实现线程安全操作，避免运行时类型断言
- **标准 `WebSocket` 升级**：通过 `github.com/gorilla/websocket` 的 `wsUpgrader.Upgrade(r.Response.Writer, r.Request, nil)` 升级连接（替代已废弃的 `r.WebSocket()`）
- **广播机制**：通过 `h.Users.RLockFunc` 遍历所有活跃 `*websocket.Conn` 并推送 `websocket.TextMessage`

### WebSocket生命周期

1. **连接升级**：用户访问 `/chat/websocket`，服务端调用 `wsUpgrader.Upgrade` 完成协议升级，并通过 `defer ws.Close()` 确保资源释放
2. **用户注册**：将昵称与连接注册到 `Names` 与 `Users`，并向所有客户端广播在线列表
3. **消息循环**：持续调用 `ws.ReadMessage()` 读取客户端消息并按 `type` 分发处理
4. **断开处理**：读取出错或连接断开时，从 `Names` 和 `Users` 中移除用户并再次广播更新后的在线列表

### 速率限制

消息限流使用 `GoFrame` 缓存的 `SetIfNotExist` 与 `TTL` 机制：

```go
cacheKey := fmt.Sprintf("ChatWebSocket:%p", ws)
if ok, _ := gcache.SetIfNotExist(ctx, cacheKey, struct{}{}, consts.ChatIntervalLimit); !ok {
    _ = h.write(ws, model.ChatMsg{
        Type: consts.ChatTypeError,
        Data: `Message sending too frequently, why not a rest first`,
        From: "",
    })
    continue
}
```

- **限制**：每条消息间隔至少 `1` 秒
- **方法**：以连接指针地址作为缓存键并设置 `TTL`
- **反馈**：触发限流时向发送方返回 `error` 类型消息

### HTML消毒

用户输入经过消毒以防止 `XSS` 攻击：

- **昵称**：使用 `ghtml.Entities()` 转换特殊字符
- **消息与发送人**：使用 `ghtml.SpecialChars()` 转义 `HTML` 实体字符
- **保护**：防止恶意脚本注入

### 模板渲染

应用使用 `GoFrame` 的模板引擎：

- **主模板**：`resource/template/chat/index.html`
- **局部模板**：基于 `Session` 状态条件渲染
  - `resource/template/chat/include/main.html`：昵称输入表单
  - `resource/template/chat/include/chat.html`：聊天界面

## 配置

配置通过 `manifest/config/config.yaml` 管理：

```yaml
server:
  address: ":8199"
  serverRoot: "resource/public"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"
  dumpRouterMap: true
  routeOverWrite: true
  accessLogEnabled: true

logger:
  level: "all"
  stdout: true
```

**关键设置：**

- **`serverRoot`**：从 `resource/public` 提供静态文件
- **`accessLogEnabled`**：记录所有 `HTTP` 访问日志
- **`dumpRouterMap`**：启动时打印完整路由表

## 前端集成

应用使用从 `resource/public/` 提供的静态资源：

- **CSS**：聊天界面样式
- **JavaScript**：`WebSocket` 客户端逻辑和 `DOM` 操作
- **Images**：图标和头像
- **Plugins**：第三方前端库
