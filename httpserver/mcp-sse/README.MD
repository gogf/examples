---
title: GoFrame MCP SSE Example
slug: /examples/httpserver/mcp-sse
keywords: [mcp, sse, server-sent events, goframe, ghttp, model context protocol, mcp-go, ai, llm, tool calling, json-rpc, streaming, http server, agent, example]
description: 'Demonstrates implementing a Model Context Protocol (MCP) server over Server-Sent Events (SSE) transport using GoFrame ghttp server and the mark3labs/mcp-go SDK. Covers MCP server setup, registering the add tool, binding GET /sse and POST /message handlers via ghttp.WrapH, and connecting from SSE-capable MCP clients or Claude Desktop through a bridge.'
hide_title: true
---

# GoFrame MCP SSE Example

This example demonstrates how to implement a [Model Context Protocol (MCP)](https://modelcontextprotocol.io/) server over `Server-Sent Events` (`SSE`) transport using `GoFrame`'s `ghttp` server and the `mark3labs/mcp-go` SDK.

## Prerequisites

- [Go](https://golang.org/dl/) `1.25.0` or higher
- [GoFrame](https://goframe.org) `v2.10.6` or higher
- An `MCP` client supporting `SSE` transport (such as `VS Code`, `Cursor`, `MCP Inspector`, or `Claude Desktop` via an `SSE` bridge)

## Installation & Running

1. Navigate to the example directory and tidy dependencies:
   ```bash
   cd httpserver/mcp-sse
   go mod tidy
   ```

2. Run the `HTTP SSE` server:
   ```bash
   go run main.go
   ```

The server listens on port `:8080` by default.

## Usage

The server exposes two `HTTP` endpoints:
- `GET /sse`: The `Server-Sent Events` endpoint for establishing the persistent connection and receiving the session-scoped message endpoint event.
- `POST /message`: The endpoint for sending `JSON-RPC` messages from the client.

### Direct SSE Testing

1. Start the server (`go run main.go`).
2. Test the `SSE` endpoint with `curl`:
   ```bash
   curl -N http://localhost:8080/sse
   ```
   Once connected, the server streams an `endpoint` event containing the `/message` URL with a `sessionId`.

### MCP Client Configuration (Native SSE Support)

If your editor or `MCP` client supports connecting directly to a remote `HTTP/SSE` `MCP` server via a configuration file, start the server first and create `.vscode/mcp.json` in your project root:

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

Notes:
- The key under `servers` (e.g., `goframe-mcp-sse`) is the server identifier used by the client.
- `url` points to the `SSE` endpoint exposed by this example: `http://localhost:8080/sse`.
- `type` specifies the transport type; use `sse` for legacy `SSE` transport (`GET /sse` + `POST /message`) (some clients also accept `http` depending on client documentation).
- `inputs` is optional and can be used to predefine input prompts depending on the client.

### Connecting with Claude Desktop

:::note
This example (`httpserver/mcp-sse/main.go`) runs a standalone `HTTP SSE` server listening on `:8080`, **not** a `stdio`-based local `MCP` server. Do **not** launch it directly via `"command": "go"` and `"args": ["run", ".../httpserver/mcp-sse/main.go"]` inside `claude_desktop_config.json`, because `ghttp` writes HTTP startup logs to `stdout` and will corrupt the `stdio` `JSON-RPC` protocol stream.
:::

To connect `Claude Desktop` to this example:

1. Start the `GoFrame MCP SSE` server independently in a terminal:
   ```bash
   cd httpserver/mcp-sse
   go run main.go
   ```
2. If your `Claude Desktop` setup uses local `stdio` server entries in `claude_desktop_config.json`, bridge the running `SSE` endpoint using a proxy such as `mcp-remote`:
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
   If your client natively supports remote `MCP` servers (Remote MCP / Connectors), configure `http://localhost:8080/sse` directly.

## Features

- **Tools**: Exposes an `add` tool that accepts two required numeric parameters (`a` and `b`) and returns their sum.
- **Example**: After connecting, you can send a calculation request from an `MCP` client:

```text
mcp add 1 and 1
```

The tool returns:

```text
结果: 1 + 1 = 2
```

## Code Structure

- `main.go`: Contains `MCP` server setup, `add` tool registration, `SSE` transport initialization, and route binding for `/sse` and `/message` using `ghttp.WrapH`.
- `go.mod`: The `Go` module dependency file.
