---
title: 'HTTP客户端SDK(httpclient)示例'
slug: /examples/httpserver/sdk-httpclient
keywords: [goframe, http, 客户端, SDK, httpclient, contrib, gclient, gf gen ctrl, 代码生成, 强类型, g.Meta, DefaultHandler, DefaultHandlerResponse, 规范路由, 微服务调用, RESTful, OpenAPI, 错误码透传]
description: '演示在 GoFrame v2.10.6 中使用官方扩展子模块 contrib/sdk/httpclient/v2 配合 gf gen ctrl -k 自动生成强类型 HTTP 客户端 SDK 的完整实践。本示例展示了共享 API 接口定义（api/user/v1）、一行命令生成服务端控制器与客户端 SDK、基于 g.Meta（path/method）复用 Req/Res 结构体发起零手写 URL 的 CRUD 调用、自动解析 ghttp.DefaultHandlerResponse 并透传结构化业务错误码（gerror.Code），以及自定义底层 gclient.Client、RawDump 调试日志和自定义 httpclient.Handler 的进阶用法。'
hide_title: true
sidebar_position: 7
---

# `HTTP` 客户端 `SDK`（`httpclient`）示例

## 介绍

在 `GoFrame` 微服务或多服务协作架构中，`contrib/sdk/httpclient/v2` 是官方独立维护的 `HTTP` 客户端 `SDK` 扩展子模块。配合 `gf gen ctrl -k` 代码生成工具，服务端与调用方可以共享同一套 `API` 协议定义（包含 `g.Meta` 中的 `path` 与 `method` 元数据以及 `IUserV1` 接口），实现**服务端控制器与客户端 `SDK` 强类型同构**：

- **零手写 `URL` 与编解码**：`httpclient.Client.Request(ctx, req, &res)` 自动读取 `req` 中的 `g.Meta`（`path` / `method`），自动替换路径参数（如 `{id}`）、拼接 `GET` 查询参数或序列化 `JSON` 请求体；
- **服务端与 `SDK` 共享同一接口**：`internal/controller/user.NewV1()` 与 `sdk.New(cfg).UserV1()` 均实现 `api/user.IUserV1`，编译期即可校验请求和响应类型；
- **结构化业务错误码透传**：内置 `httpclient.DefaultHandler` 自动解包 `ghttp.DefaultHandlerResponse`，当服务端返回非 `0` 业务码（如 `gcode.CodeNotFound`）时还原为携带对应 `gcode` 的 `gerror`；
- **高度可扩展**：支持注入自定义 `*gclient.Client`（超时、鉴权请求头、中间件）、开启 `RawDump` 输出原始报文，以及实现自定义 `httpclient.Handler` 对接非标准响应格式。

## 环境要求

- [Go](https://golang.org/dl/) `1.25` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6`
- `github.com/gogf/gf/contrib/sdk/httpclient/v2` `v2.10.6`
- （可选）[GoFrame CLI](https://goframe.org/docs/cli)（如需重新执行 `gf gen ctrl`）

## 目录结构

```text
.
├── api/
│   └── user/
│       ├── user.go                    # gf gen ctrl 生成的共享接口 IUserV1
│       └── v1/
│           └── user.go                # 带 g.Meta(path/method) 的 API Req/Res 定义
├── hack/
│   └── config.yaml                    # gf gen ctrl 代码生成配置示例
├── internal/
│   ├── controller/
│   │   └── user/
│   │       ├── user.go                # 控制器包文件
│   │       ├── user_new.go            # NewV1() 返回 user.IUserV1
│   │       └── user_v1_user.go        # 内存版 CRUD 控制器实现
│   └── server/
│       └── server.go                  # HTTP 服务装配（MiddlewareHandlerResponse + OpenAPI）
├── sdk/                               # gf gen ctrl -k sdk 自动生成的客户端 SDK
│   ├── sdk.go                         # sdk.New(httpclient.Config) IClient
│   ├── sdk.iclient.go                 # IClient 接口定义
│   └── sdk_user_v1.go                 # implementerUserV1（内嵌 *httpclient.Client）
├── server/
│   └── main.go                        # 独立服务端启动入口（监听 :8000）
├── client/
│   └── main.go                        # 独立客户端调用入口（访问 http://127.0.0.1:8000）
├── main.go                            # 一体化演示入口（自动起停临时端口服务并执行全部场景）
├── main_test.go                       # 端到端自动化测试
├── go.mod                             # Go 模块文件
└── go.sum                             # Go 模块校验和
```

## 快速运行

### 方式一：一键运行一体化演示（推荐）

自动启动本地临时端口 `HTTP` 服务并依次演示自动生成 `SDK`、`httpclient.Client.Request` 直接调用、业务错误码透传和自定义 `Handler`：

```bash
cd httpserver/sdk-httpclient
go mod tidy
go run .
```

### 方式二：运行端到端自动化测试

```bash
go test -v ./...
```

### 方式三：前后端分离进程运行

```bash
# 终端 1：启动服务端（监听 :8000，Swagger UI 位于 http://127.0.0.1:8000/swagger）
go run ./server

# 终端 2：运行客户端 SDK 调用示例
go run ./client
```

## 使用 `gf gen ctrl` 生成客户端 `SDK`

在包含 `api/user/v1/user.go` 的项目中，执行以下命令即可同时生成共享接口、服务端控制器骨架和强类型 `HTTP` 客户端 `SDK`：

```bash
gf gen ctrl -s api -d internal/controller -k sdk -m
```

也可以将参数固化在 `hack/config.yaml` 中后直接执行 `gf gen ctrl`：

```yaml
gfcli:
  gen:
    ctrl:
      - srcFolder: "api"
        dstFolder: "internal/controller"
        sdkPath: "sdk"
        sdkStdVersion: false
        sdkNoV1: false
        merge: true
```

### `gf gen ctrl` `SDK` 相关参数说明

| 参数（短名 / 全名） | 默认值 | 说明 |
| --- | --- | --- |
| `-s` / `--srcFolder` | `api` | `API` 定义源码目录路径。 |
| `-d` / `--dstFolder` | `internal/controller` | 服务端控制器代码生成目录路径。 |
| `-k` / `--sdkPath` | 空（不生成） | 指定客户端 `SDK` 代码生成目录（如 `sdk`），填写后启用 `SDK` 生成。 |
| `-v` / `--sdkStdVersion` | `false` | 是否为生成的 `SDK` 请求路径自动追加标准版本前缀（如 `/api/v1`）。 |
| `-n` / `--sdkNoV1` | `false` | 当版本为 `v1` 时，是否省略方法名中的 `V1` 后缀（例如生成 `User()` 而非 `UserV1()`）。 |
| `-m` / `--merge` | `false` | 按 `API` 源文件名合并生成控制器文件。 |
| `-c` / `--clear` | `false` | 自动清理 `API` 定义已移除且尚未实现的控制器文件。 |

## 核心用法解析

### 1. `httpclient.Config` 配置项

`contrib/sdk/httpclient/v2` 通过 `httpclient.Config` 初始化客户端：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `URL` | `string` | 必填，目标服务地址（如 `http://127.0.0.1:8000` 或 `http://user.svc.local`）。 |
| `Client` | `*gclient.Client` | 可选，自定义底层 `GoFrame HTTP` 客户端（可配置超时、认证 `Header`、重试或链路追踪中间件）。 |
| `Handler` | `httpclient.Handler` | 可选，自定义响应解析器；留空时默认使用 `httpclient.NewDefaultHandler(Logger, RawDump)`。 |
| `Logger` | `*glog.Logger` | 可选，日志组件；当 `RawDump: true` 且未指定时默认使用 `g.Log()`。 |
| `RawDump` | `bool` | 是否在调试日志中输出完整的原始 `HTTP` 请求与响应报文。 |

### 2. 通过生成的 `SDK` 发起强类型调用

```go
apiClient := sdk.New(httpclient.Config{
	URL:    "http://127.0.0.1:8000",
	Client: g.Client().Timeout(5 * time.Second).SetHeader("X-Client", "goframe-sdk"),
})

createRes, err := apiClient.UserV1().Create(ctx, &v1.CreateReq{
	Name:  "Alice",
	Email: "alice@example.com",
})
```

### 3. 直接使用 `httpclient.Client.Request`

如果不经过 `gf gen ctrl` 封装层，也可以直接复用任何带 `g.Meta` 的请求结构体发起调用：

```go
directClient := httpclient.New(httpclient.Config{
	URL: "http://127.0.0.1:8000",
})
var res v1.GetOneRes
err := directClient.Request(ctx, &v1.GetOneReq{Id: 1}, &res)
```

### 4. 自定义 `httpclient.Handler` 对接非标准响应

当目标端点不返回 `ghttp.DefaultHandlerResponse`（例如纯文本 `/health` 探针或第三方自定义信封）时，只需实现 `httpclient.Handler` 接口即可：

```go
type PlainTextHandler struct{}

func (PlainTextHandler) HandleResponse(_ context.Context, res *gclient.Response, out any) error {
	defer res.Close()
	ptr, ok := out.(*string)
	if !ok {
		return gerror.NewCodef(gcode.CodeInvalidParameter, "expected *string output, got %T", out)
	}
	*ptr = res.ReadAllString()
	return nil
}
```

## 注意事项

- `gf gen ctrl -k sdk` 首次生成 `sdk/sdk.go` 时（一次性文件，供用户自由扩展），模板中可能带有预置导入包；若未在自定义逻辑中使用，请按本示例清理未使用的导入以通过编译。
- 使用自动生成的 `sdk.New(httpclient.Config{URL: ...})` 时，建议始终提供完整的协议前缀（如 `http://` 或 `https://`），以确保各版本实现器拼接 `Prefix` 后地址完整。
- 默认 `httpclient.DefaultHandler` 要求服务端使用 `ghttp.MiddlewareHandlerResponse`（返回包含 `code`/`message`/`data` 的 `ghttp.DefaultHandlerResponse` `JSON` 结构）；若服务端采用自定义响应格式，请通过 `Config.Handler` 注入对应的 `httpclient.Handler` 实现。
- `httpclient.Client.handlePath` 使用 `gconv.MapStrStr(in)` 替换路径占位符（如 `{id}`），请确保请求结构体中对应字段的 `json` 标签名与路径占位符名称一致。
