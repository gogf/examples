---
title: GoFrame MCP SSE 示例
slug: /examples/httpserver/mcp-sse
keywords: [mcp, sse, server-sent events, 服务器发送事件, goframe, ghttp, 模型上下文协议, model context protocol, mcp-go, ai, llm, 工具调用, json-rpc, 流式传输, http服务器, 示例]
description: '演示使用 GoFrame 的 ghttp 服务器和 mark3labs/mcp-go SDK，通过 Server-Sent Events（SSE）传输协议实现模型上下文协议（MCP）服务器。本示例展示了 MCP 服务器初始化、add 加法工具注册、使用 ghttp.WrapH 绑定 GET /sse 与 POST /message 端点，以及在支持远程 SSE 的 MCP 客户端或通过桥接工具在 Claude Desktop 中接入的方法。'
hide_title: true
---

# GoFrame MCP SSE 示例

本示例展示了如何使用 `GoFrame` 的 `ghttp` 服务器和 `mark3labs/mcp-go` SDK，基于 `Server-Sent Events`（`SSE`）传输协议实现 [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) 服务器。

## 环境要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本
- 支持 `SSE` 传输的 `MCP` 客户端（例如 `VS Code`、`Cursor`、`MCP Inspector`，或在 `Claude Desktop` 中配合 `SSE` 桥接工具使用）

## 安装与运行

1. 进入示例目录并同步依赖模块：
   ```bash
   cd httpserver/mcp-sse
   go mod tidy
   ```

2. 启动 `HTTP SSE` 服务器：
   ```bash
   go run main.go
   ```

服务器默认监听 `:8080` 端口。

## 用法

服务器暴露了两个 `HTTP` 端点：
- `GET /sse`：用于建立 `Server-Sent Events` 长连接，并在连接建立后下发当前会话对应的消息提交地址（`endpoint` 事件）。
- `POST /message`：用于接收客户端发送的 `JSON-RPC` 请求消息。

### 直接测试 SSE 端点

1. 启动服务器（`go run main.go`）。
2. 使用 `curl` 验证 `SSE` 端点连接：
   ```bash
   curl -N http://localhost:8080/sse
   ```
   连接成功后，服务端将推送包含 `sessionId` 的 `/message` 端点地址。

### MCP 客户端配置（原生支持 SSE）

如果你的客户端或 `IDE` 支持通过配置文件直接连接远程 `HTTP/SSE` 类型的 `MCP` 服务器，请先在终端运行本示例服务，然后在项目根目录下创建 `.vscode/mcp.json`：

```json
{
  "servers": {
    "goframe-mcp-sse": {
      "url": "http://localhost:8080/sse",
      "type": "sse"
    }
  },
  "inputs": []
}
```

说明：
- `servers` 下的键名（例如 `goframe-mcp-sse`）为服务器标识名称。
- `url` 指向本示例的 `SSE` 端点 `http://localhost:8080/sse`。
- `type` 指定传输类型；对于传统 `SSE` 端点（`GET /sse` + `POST /message`）请填写 `sse`（部分客户端兼容写作 `http`，具体以客户端文档为准）。
- `inputs` 为可选项，用于在客户端中预置输入参数。

### 连接 Claude Desktop

:::note
本示例（`httpserver/mcp-sse/main.go`）启动的是监听 `:8080` 端口的独立 `HTTP SSE` 服务器，**并非**基于标准输入输出（`stdio`）的本地 `MCP` 服务。请**不要**在 `claude_desktop_config.json` 中使用 `"command": "go"` + `"args": ["run", ".../httpserver/mcp-sse/main.go"]` 直接拉起进程，否则 `ghttp` 向 `stdout` 输出的启动日志会破坏 `stdio` 的 `JSON-RPC` 协议流。
:::

如需在 `Claude Desktop` 中接入本示例，请按以下步骤操作：

1. 在本地终端单独启动 `GoFrame MCP SSE` 服务器：
   ```bash
   cd httpserver/mcp-sse
   go run main.go
   ```
2. 若你的 `Claude Desktop` 版本仅支持本地 `stdio` 命令配置，可通过 `mcp-remote` 等桥接工具将远程 `SSE` 端点代理为 `stdio`，并在 `claude_desktop_config.json` 中添加如下配置：
   ```json
   {
     "mcpServers": {
       "goframe-mcp-sse": {
         "command": "npx",
         "args": ["-y", "mcp-remote", "http://localhost:8080/sse"]
       }
     }
   }
   ```
   如果你使用的客户端已原生支持远程 `MCP` 连接（Remote MCP / Connectors），则可直接填写 `http://localhost:8080/sse` 进行连接。

## 功能

- **工具**：注册了一个名为 `add` 的工具，接收两个必填数字参数（`a` 和 `b`），并返回两者之和。
- **调用示例**：连接到本服务后，可通过 `MCP` 客户端发起计算请求：

```text
mcp 计算 一加一
```

或英文：

```text
mcp add 1 and 1
```

工具返回结果：

```text
结果: 1 + 1 = 2
```

## 代码结构

- `main.go`：包含 `MCP` 服务器初始化、`add` 工具注册、`SSE` 传输层创建，以及使用 `ghttp.WrapH` 将 `/sse` 与 `/message` 处理器绑定到 `GoFrame` `HTTP` 服务器的代码。
- `go.mod`：`Go` 模块依赖定义文件。
