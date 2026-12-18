---
title: HTTP带数据库
slug: /examples/observability/trace/http-with-db
keywords: [链路跟踪, 分布式追踪, opentelemetry, otlp, otlphttp, jaeger, http, 数据库, mysql, redis, orm缓存, gtrace, ghttp, 可观测性, goframe, 示例]
description: '演示在 GoFrame 中使用 OpenTelemetry（otlphttp）实现 HTTP 服务与 MySQL、Redis 数据库操作的端到端分布式链路跟踪。本示例展示了本地 Jaeger OTLP/HTTP 接入配置、跨 HTTP 客户端与服务端的上下文传播、MySQL ORM 查询与 Redis 缓存适配器自动链路埋点，以及 /user/insert、/user/query、/user/delete 接口的完整调用与可视化排查。'
hide_title: true
sidebar_position: 1
---

# 链路跟踪 - HTTP带数据库

## 简介

本示例演示了如何在 `GoFrame` 中基于 `OpenTelemetry`（`otlphttp`）实现 `HTTP` 服务与 `MySQL`、`Redis` 交互的端到端分布式链路跟踪。主要展示：
- 配置 `HTTP` 客户端与服务端的 `OTLP/HTTP` 链路追踪
- 自动跟踪 `MySQL` 数据库查询与 `Redis` 缓存操作
- 在客户端与服务端之间传播 `Trace` 上下文
- 在 `Jaeger UI` 中可视化查看完整调用链

## 环境要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [Git](https://git-scm.com/downloads)
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本
- [GoFrame MySQL 驱动](https://github.com/gogf/gf/tree/master/contrib/drivers/mysql)
- [GoFrame Redis 驱动](https://github.com/gogf/gf/tree/master/contrib/nosql/redis)
- [GoFrame OpenTelemetry OTLP/HTTP 追踪组件](https://github.com/gogf/gf/tree/master/contrib/trace/otlphttp)

## 目录结构

```text
.
├── client/          # 客户端示例
│   └── client.go    # 带链路跟踪的 HTTP 客户端
├── server/          # 服务端示例
│   ├── server.go    # 带链路跟踪的 HTTP 服务端
│   └── config.yaml  # 服务端数据库与 Redis 配置
├── sql.sql          # 数据库表结构脚本
├── go.mod           # Go 模块文件
└── go.sum           # Go 模块校验和
```

## 功能特性

本示例展示以下核心能力：
1. **分布式链路跟踪**：通过 `otlphttp.Init` 注册全局 `TracerProvider`，自动生成并上报 `Span`，通过 `Jaeger` 可视化调用链。
2. **数据库与缓存自动埋点**：`GoFrame` 的 `ORM`（`MySQL` 驱动）和 `Redis` 缓存适配器（`gcache.NewAdapterRedis`）均内置 `OpenTelemetry` 埋点，无需手写数据库 `Span`。
3. **跨服务上下文传播**：`g.Client()` 与 `ghttp.Server` 自动通过 `HTTP` 请求头传播 `W3C TraceContext` 与 `Baggage`。

## 前置条件

1. 运行 `MySQL` 实例：
   ```bash
   docker run -d --name mysql \
   -p 3306:3306 \
   -e MYSQL_DATABASE=test \
   -e MYSQL_ROOT_PASSWORD=12345678 \
   mysql:5.7
   ```

2. 初始化数据库表结构：
   ```bash
   # 导入表结构到 MySQL 容器
   docker exec -i mysql mysql -uroot -p12345678 test < sql.sql
   ```

3. 运行 `Redis` 实例：
   ```bash
   docker run -d --name redis \
   -p 6379:6379 \
   redis:6.0
   ```

4. 运行本地 `Jaeger` 实例（开启 `4318` 端口接收 `OTLP/HTTP` 链路数据）：
   ```bash
   docker run --rm --name jaeger \
   -e COLLECTOR_ZIPKIN_HOST_PORT=:9411 \
   -p 6831:6831/udp \
   -p 6832:6832/udp \
   -p 5778:5778 \
   -p 16686:16686 \
   -p 4317:4317 \
   -p 4318:4318 \
   -p 14250:14250 \
   -p 14268:14268 \
   -p 14269:14269 \
   -p 9411:9411 \
   jaegertracing/all-in-one:1.55
   ```

## 配置说明

### 数据库与 Redis 配置

服务端配置定义在 `server/config.yaml` 中：

```yaml
database:
  logger:
    level: "all"                    # 记录所有 SQL 操作
    stdout: true                    # 打印到标准输出
  default:
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/test"
    debug: true                     # 启用调试模式

redis:
  default:
    address: 127.0.0.1:6379         # 默认 Redis 实例
    db:      0
  cache:
    address: 127.0.0.1:6379         # 缓存 Redis 实例
    db:      1
```

### OTLP/HTTP 追踪端点配置

`server/server.go` 与 `client/client.go` 默认配置为上报至本地 `Jaeger` 的 `OTLP/HTTP` 接收端点：

```go
const (
    serviceName = "otlp-http-server-with-db" // 客户端为 "otlp-http-client-with-db"
    endpoint    = "localhost:4318"           // 本地 Jaeger OTLP/HTTP 端口
    path        = "/v1/traces"               // 标准 OTLP/HTTP Traces 路径
)
```

:::tip
如果你需要将链路数据上报至云端可观测平台（例如阿里云链路追踪 `ARMS`/`SLS` 或其他远程 `OTel Collector`），请将 `server/server.go` 和 `client/client.go` 中的 `endpoint` 与 `path` 替换为对应平台提供的 `OTLP/HTTP` 地址和路径（例如 `tracing-analysis-dc-hz.aliyuncs.com` 与 `adapt_******_******/api/otlp/traces`）。
:::

## 使用说明

1. 启动服务端（在 `server` 目录下运行以便自动加载 `config.yaml`）：
   ```bash
   cd server
   go run server.go
   ```

2. 运行客户端发起链路请求：
   ```bash
   cd client
   go run client.go
   ```

3. 查看链路跟踪：
   在浏览器中打开 `http://localhost:16686`，在 `Jaeger UI` 中选择 `otlp-http-client-with-db` 或 `otlp-http-server-with-db` 查看完整的端到端调用链（包含 `HTTP`、`MySQL` 和 `Redis` 的 `Span`）。

## API 接口

服务端通过 `group.ALL("/user", new(cTrace))` 将控制器方法注册在 `/user` 路由前缀下，并启用了 `ghttp.MiddlewareHandlerResponse` 统一响应包装中间件，对外提供以下 `HTTP` 接口（监听 `:8000`）：

1. 插入用户
   ```text
   POST /user/insert
   请求: {"Name": "string"}
   响应: {"code": 0, "message": "", "data": {"ID": 1}}
   ```

2. 查询用户
   ```text
   GET /user/query?ID=1
   请求: {"ID": 1}
   响应: {"code": 0, "message": "", "data": {"User": {"uid": 1, "name": "john"}}}
   ```

3. 删除用户（由于使用 `group.ALL` 注册，支持 `DELETE` 或 `POST`；客户端示例使用 `POST` 请求）
   ```text
   DELETE /user/delete
   请求: {"Id": 1}
   响应: {"code": 0, "message": "", "data": {}}
   ```

## 实现说明

1. 服务端实现（`server/server.go`）
   ```go
   import (
       _ "github.com/gogf/gf/contrib/drivers/mysql/v2"
       _ "github.com/gogf/gf/contrib/nosql/redis/v2"
       "github.com/gogf/gf/contrib/trace/otlphttp/v2"
   )

   // 初始化 OTLP/HTTP 链路追踪
   shutdown, err := otlphttp.Init(serviceName, endpoint, path)
   if err != nil {
       g.Log().Fatal(ctx, err)
   }
   defer shutdown(ctx)

   // 配置 Redis 作为 ORM 缓存适配器
   g.DB().GetCache().SetAdapter(gcache.NewAdapterRedis(g.Redis()))

   // 启动 HTTP 服务器并注册 /user 路由前缀
   s := g.Server()
   s.Use(ghttp.MiddlewareHandlerResponse)
   s.Group("/", func(group *ghttp.RouterGroup) {
       group.ALL("/user", new(cTrace))
   })
   s.SetPort(8000)
   s.Run()
   ```

   查询用户信息（优先读取 `Redis` 缓存，未命中时回源 `MySQL`）：
   ```go
   func (c *cTrace) Query(ctx context.Context, req *QueryReq) (res *QueryRes, err error) {
       one, err := g.Model("user").Ctx(ctx).Cache(gdb.CacheOption{
           Duration: 5 * time.Second,
           Name:     c.userCacheKey(req.ID),
           Force:    false,
       }).WherePri(req.ID).One()
       if err != nil {
           return nil, err
       }
       res = &QueryRes{
           User: one,
       }
       return
   }
   ```

2. 客户端实现（`client/client.go`）
   ```go
   // 创建根跟踪 Span
   ctx, span := gtrace.NewSpan(gctx.New(), "StartRequests")
   defer span.End()

   // 发送带链路上下文的 HTTP 请求
   err = client.PostVar(ctx, "http://127.0.0.1:8000/user/insert", g.Map{
       "name": "john",
   }).Scan(&insertRes)
   ```

## 故障排查

1. **`MySQL` 连接问题**：
   - 确认容器已启动：`docker ps | grep mysql`
   - 验证连接：`docker exec -it mysql mysql -uroot -p12345678 -e "SELECT 1"`
   - 验证表结构：`docker exec -it mysql mysql -uroot -p12345678 test -e "DESC user"`
2. **`Redis` 连接问题**：
   - 确认容器已启动：`docker ps | grep redis`
   - 测试连通性：`docker exec -it redis redis-cli ping`
   - 确认 `server/server.go` 已匿名导入 `_ "github.com/gogf/gf/contrib/nosql/redis/v2"`
3. **链路未上报到 `Jaeger`**：
   - 确认 `Jaeger` 容器已启动且映射了 `4318` 与 `16686` 端口：`docker ps | grep jaeger`
   - 确认 `server/server.go` 与 `client/client.go` 中的 `endpoint` 为 `localhost:4318`、`path` 为 `/v1/traces`
4. **`HTTP` 请求问题**：
   - 确认服务端在 `:8000` 端口正常运行：`curl "http://127.0.0.1:8000/user/query?id=1"`
   - 检查服务端终端输出日志定位具体错误原因
