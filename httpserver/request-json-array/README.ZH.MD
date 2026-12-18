---
title: 'JSON数组请求体(body:"*")示例'
slug: /examples/httpserver/request-json-array
keywords: [goframe, http, 服务器, ghttp, json, 数组, 请求体, 'body:"*"', 规范路由, 严格路由, 参数绑定, 参数校验, OpenAPI, Swagger, goai, RESTful, 批量接口, gtag]
description: '演示在 GoFrame v2.10.4 及以上版本（基于 v2.10.6 验证）的 HTTP Server 规范路由中，使用结构体字段标签 body:"*" 直接接收顶层 JSON 数组请求体。示例涵盖批量接口整包绑定与元素级数据校验、与 path/query/header 参数混用及同名查询参数防污染、使用指针切片区分省略请求体与空数组 []、非数组请求体自动拦截，以及 OpenAPIv3 array requestBody 与 Swagger UI 文档自动生成，并重点说明使用 body:"*" 而非已废弃临时方案 in:"body" 的规范约束。'
hide_title: true
sidebar_position: 6
---

# `JSON` 数组请求体（`body:"*"`）示例

## 介绍

本示例展示了如何在 `GoFrame`（`v2.10.4+`，基于 `v2.10.6` 验证）的 `HTTP Server` 规范路由中，通过 `body:"*"` 字段标签直接接收顶层 `JSON` 数组请求体（例如 `[{"name":"Alice"}, {"name":"Bob"}]`），无需再外层包裹一个对象键。

示例完整演示了以下能力：

- **顶层 `JSON` 数组整包绑定与元素校验**：将请求体直接绑定到切片字段（如 `Items []UserItem`），并自动触发切片及元素字段的 `v` 校验规则；
- **与 `path` / `query` / `header` 参数混用**：在同一请求结构体中混合声明路径参数（`in:"path"`）、查询参数（`in:"query"`）、请求头参数（`in:"header"`）和 `body:"*"` 字段，且同名查询参数不会覆盖或污染 `body:"*"` 字段；
- **可选数组请求体（`*[]T`）**：使用切片指针区分“未传请求体（`nil`）”与“传入空数组 `[]`（非 `nil` 且长度为 `0`）”；
- **非数组请求体拦截**：当客户端误传 `JSON` 对象（`{...}`）、表单或 `multipart` 请求体时，框架自动返回 `gcode.CodeInvalidParameter`（错误码 `53`），避免静默绑定为空切片；
- **自动生成 `OpenAPIv3` 数组文档**：`/api.json` 与 `/swagger` 自动将 `body:"*"` 字段生成为 `requestBody`（`schema.type: "array"`），不会将其重复列入 `parameters`。

:::warning 重要提示：请使用 `body:"*"`，切勿使用 `in:"body"`
`GoFrame` 在 `v2.10.4` 开发阶段（`#4898`）曾短暂采用 `in:"body"` 作为临时方案，随后在正式发布前（`#4932`）已统一替换为语义更清晰的 `body:"*"`（对应 `util/gtag` 中的常量 `gtag.Body` 与 `gtag.BodyValueAll`）。`in` 标签仅用于 `OpenAPI` 参数位置（`path` / `query` / `header` / `cookie`），请勿在业务代码中使用已废弃的 `in:"body"`，也不要在同一字段上同时标注 `body:"*"` 与 `in:"..."`。
:::

## 环境要求

- [Go](https://golang.org/dl/) `1.25` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6`（`body:"*"` 最低要求 `v2.10.4`）

## 目录结构

```text
.
├── go.mod        # Go 模块文件（github.com/gogf/gf/v2 v2.10.6）
├── go.sum        # Go 模块校验和
├── main.go       # HTTP 服务入口、规范路由请求/响应结构体与 OpenAPI 配置
└── main_test.go  # 自动化测试（覆盖正常绑定、校验、非数组拦截与 OpenAPIv3 校验）
```

## 快速运行

1. 运行内置自动化测试（验证所有场景及 `OpenAPIv3` 文档结构）：

   ```bash
   cd httpserver/request-json-array
   go mod tidy
   go test -v ./...
   ```

2. 启动 `HTTP` 服务：

   ```bash
   go run main.go
   ```

3. 使用 `curl` 测试各接口：

   ```bash
   # 1. 批量创建用户（顶层 JSON 数组请求体 + 元素级校验）
   curl -X POST "http://127.0.0.1:8000/v1/users/batch" \
     -H "Content-Type: application/json" \
     -d '[{"name":"Alice","email":"alice@example.com"},{"name":"Bob","email":"bob@example.com"}]'

   # 2. 混用 path / query / header 与 JSON 数组请求体（同名 query 参数 ?messages=oops 不会污染 body）
   curl -X POST "http://127.0.0.1:8000/v1/tenants/acme/messages?dryRun=true&messages=oops" \
     -H "Content-Type: application/json" \
     -H "X-Request-Id: req-2026-001" \
     -d '[{"role":"system","content":"You are helpful."},{"role":"user","content":"Hello GoFrame!"}]'

   # 3. 可选指针切片：传入空数组 []（bodyPresent=true, groupCount=0）
   curl -X POST "http://127.0.0.1:8000/v1/tags/sync?namespace=prod" \
     -H "Content-Type: application/json" \
     -d '[]'

   # 4. 传入 JSON 对象（将被框架拦截，返回 code=53 Invalid Parameter）
   curl -X POST "http://127.0.0.1:8000/v1/users/batch" \
     -H "Content-Type: application/json" \
     -d '{"items":[{"name":"Alice","email":"alice@example.com"}]}'
   ```

4. 查看自动生成的接口文档：
   - `Swagger UI`：`http://127.0.0.1:8000/swagger`
   - `OpenAPIv3 JSON`：`http://127.0.0.1:8000/api.json`

## 核心实现与标签约束

### 请求结构体定义示例

```go
type SendTenantMessagesReq struct {
	g.Meta    `path:"/v1/tenants/{tenantId}/messages" method:"post" mime:"application/json" tags:"Messages"`
	TenantId  string        `json:"tenantId"     in:"path"   v:"required" dc:"Tenant identifier"`
	DryRun    bool          `json:"dryRun"       in:"query"  d:"false"    dc:"Validate without persisting"`
	RequestId string        `json:"X-Request-Id" in:"header"              dc:"Optional trace request ID header"`
	Messages  []ChatMessage `json:"messages"     body:"*"    v:"required" dc:"Message array payload"`
}
```

### 路由注册期约束规则

`GoFrame` 在路由注册阶段通过 `checkAndCreateReqBodyField()` 对 `body` 标签进行严格校验，违反以下任意规则将在启动注册路由时立即报错：

| 约束项 | 说明 |
| --- | --- |
| 标签取值 | 仅允许 `body:"*"`（`gtag.BodyValueAll`），其他取值（包括空字符串 `body:""`）均为非法。 |
| 数量限制 | 每个请求结构体中最多只能有 **1 个** 字段标注 `body:"*"`。 |
| 与 `in` 标签互斥 | 标注 `body:"*"` 的字段不能同时标注 `in:"..."`（如 `in:"query"`）。 |
| 字段类型要求 | 必须为切片类型（`[]T`）或切片指针（`*[]T`）；不支持固定长度数组（`[N]T`，建议改用切片加长度校验）、结构体、`map`、基础标量类型以及文件上传类型（`*ghttp.UploadFile`、`[]*ghttp.UploadFile`、`ghttp.UploadFiles`）。 |

### 自动生成的 `OpenAPIv3` 片段

对于上述 `SendTenantMessagesReq`，`/api.json` 会自动生成如下结构：
- `parameters` 仅包含 `tenantId`（`in: path`）、`dryRun`（`in: query`）和 `X-Request-Id`（`in: header`），不会包含 `messages`；
- `requestBody.required` 会根据 `v:"required"` 自动设置为 `true`；
- `requestBody.content["application/json"].schema` 为 `type: "array"`，其 `items.$ref` 指向 `components.schemas` 中的 `ChatMessage` 定义。

## 注意事项

- 若请求体本身是普通 `JSON` 对象（例如 `{"name":"Alice","age":20}`），直接将其字段定义为请求结构体普通字段即可，**不需要**使用 `body:"*"`。
- 文件上传通过 `multipart/form-data` 传输，由普通请求结构体字段（`*ghttp.UploadFile` / `ghttp.UploadFiles`）接收，不能标注 `body:"*"`。
- 当需要返回顶层 `JSON` 数组响应时，可配合参考 [JSON数组响应](../response-json-array/response-json-array.md) 示例。
