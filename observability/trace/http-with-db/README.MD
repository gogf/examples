---
title: HTTP with Database
slug: /examples/observability/trace/http-with-db
keywords: [trace, distributed tracing, opentelemetry, otlp, otlphttp, jaeger, http, database, mysql, redis, orm cache, gtrace, ghttp, observability, goframe, example]
description: 'Demonstrates end-to-end distributed tracing for HTTP services interacting with MySQL and Redis using GoFrame and OpenTelemetry (otlphttp). Covers local Jaeger OTLP/HTTP endpoint setup, trace context propagation between HTTP client and server, automatic instrumentation for MySQL ORM queries and Redis cache adapter, and /user/insert, /user/query, and /user/delete endpoints.'
hide_title: true
---

# Tracing - HTTP with Database

## Description

This example demonstrates how to implement end-to-end distributed tracing in an `HTTP` service interacting with `MySQL` and `Redis` using `GoFrame` and `OpenTelemetry` (`otlphttp`). It shows how to:
- Configure `OTLP/HTTP` tracing in both `HTTP` client and server
- Automatically trace `MySQL` database queries and `Redis` cache operations
- Propagate trace context across `HTTP` requests
- Visualize complete distributed traces in `Jaeger UI`

## Requirements

- [Go](https://golang.org/dl/) `1.25.0` or higher
- [Git](https://git-scm.com/downloads)
- [GoFrame](https://goframe.org) `v2.10.6` or higher
- [GoFrame MySQL Driver](https://github.com/gogf/gf/tree/master/contrib/drivers/mysql)
- [GoFrame Redis Driver](https://github.com/gogf/gf/tree/master/contrib/nosql/redis)
- [GoFrame OpenTelemetry OTLP/HTTP Tracing](https://github.com/gogf/gf/tree/master/contrib/trace/otlphttp)

## Structure

```text
.
├── client/          # Client example
│   └── client.go    # HTTP client with tracing
├── server/          # Server example
│   ├── server.go    # HTTP server with tracing
│   └── config.yaml  # Server database and Redis configuration
├── sql.sql          # Database schema script
├── go.mod           # Go module file
└── go.sum           # Go module checksums
```

## Features

The example showcases the following capabilities:
1. **Distributed Tracing**: Registers the global `TracerProvider` via `otlphttp.Init`, automatically creates and exports spans, and visualizes traces in `Jaeger`.
2. **Automatic Database & Cache Instrumentation**: `GoFrame`'s `ORM` (`MySQL` driver) and `Redis` cache adapter (`gcache.NewAdapterRedis`) include built-in `OpenTelemetry` tracing out of the box.
3. **Cross-Service Context Propagation**: `g.Client()` and `ghttp.Server` automatically propagate `W3C TraceContext` and `Baggage` headers over `HTTP`.

## Prerequisites

1. Run a `MySQL` instance:
   ```bash
   docker run -d --name mysql \
   -p 3306:3306 \
   -e MYSQL_DATABASE=test \
   -e MYSQL_ROOT_PASSWORD=12345678 \
   mysql:5.7
   ```

2. Initialize the database schema:
   ```bash
   # Import schema into the MySQL container
   docker exec -i mysql mysql -uroot -p12345678 test < sql.sql
   ```

3. Run a `Redis` instance:
   ```bash
   docker run -d --name redis \
   -p 6379:6379 \
   redis:6.0
   ```

4. Run a local `Jaeger` instance (exposing port `4318` for `OTLP/HTTP` ingestion):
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

## Configuration

### Database and Redis Configuration

The server configuration is defined in `server/config.yaml`:

```yaml
database:
  logger:
    level: "all"                    # Log all SQL operations
    stdout: true                    # Print to stdout
  default:
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/test"
    debug: true                     # Enable debug mode

redis:
  default:
    address: 127.0.0.1:6379         # Default Redis instance
    db:      0
  cache:
    address: 127.0.0.1:6379         # Cache Redis instance
    db:      1
```

### OTLP/HTTP Tracing Endpoint Configuration

Both `server/server.go` and `client/client.go` default to the local `Jaeger` `OTLP/HTTP` receiver:

```go
const (
    serviceName = "otlp-http-server-with-db" // Client uses "otlp-http-client-with-db"
    endpoint    = "localhost:4318"           // Local Jaeger OTLP/HTTP port
    path        = "/v1/traces"               // Standard OTLP/HTTP traces path
)
```

:::tip
If you want to export traces to a remote `OTel Collector` or cloud APM backend (such as Aliyun Tracing Analysis), replace `endpoint` and `path` in `server/server.go` and `client/client.go` with your provider's `OTLP/HTTP` endpoint and URL path (for example, `tracing-analysis-dc-hz.aliyuncs.com` and `adapt_******_******/api/otlp/traces`).
:::

## Usage

1. Start the server (run from the `server` directory so `config.yaml` is loaded automatically):
   ```bash
   cd server
   go run server.go
   ```

2. Run the client to send traced requests:
   ```bash
   cd client
   go run client.go
   ```

3. View traces:
   Open `http://localhost:16686` in your browser and select `otlp-http-client-with-db` or `otlp-http-server-with-db` in `Jaeger UI` to inspect the full end-to-end trace (including `HTTP`, `MySQL`, and `Redis` spans).

## API Endpoints

The server registers the controller under the `/user` route prefix via `group.ALL("/user", new(cTrace))` with `ghttp.MiddlewareHandlerResponse` enabled, exposing the following endpoints on port `:8000`:

1. Insert User
   ```text
   POST /user/insert
   Request: {"Name": "string"}
   Response: {"code": 0, "message": "", "data": {"ID": 1}}
   ```

2. Query User
   ```text
   GET /user/query?ID=1
   Request: {"ID": 1}
   Response: {"code": 0, "message": "", "data": {"User": {"uid": 1, "name": "john"}}}
   ```

3. Delete User (registered via `group.ALL`, supporting both `DELETE` and `POST`; the client example uses `POST`)
   ```text
   DELETE /user/delete
   Request: {"Id": 1}
   Response: {"code": 0, "message": "", "data": {}}
   ```

## Implementation Details

1. Server Implementation (`server/server.go`)
   ```go
   import (
       _ "github.com/gogf/gf/contrib/drivers/mysql/v2"
       _ "github.com/gogf/gf/contrib/nosql/redis/v2"
       "github.com/gogf/gf/contrib/trace/otlphttp/v2"
   )

   // Initialize OTLP/HTTP tracing
   shutdown, err := otlphttp.Init(serviceName, endpoint, path)
   if err != nil {
       g.Log().Fatal(ctx, err)
   }
   defer shutdown(ctx)

   // Configure Redis as the ORM cache adapter
   g.DB().GetCache().SetAdapter(gcache.NewAdapterRedis(g.Redis()))

   // Start HTTP server with /user route prefix
   s := g.Server()
   s.Use(ghttp.MiddlewareHandlerResponse)
   s.Group("/", func(group *ghttp.RouterGroup) {
       group.ALL("/user", new(cTrace))
   })
   s.SetPort(8000)
   s.Run()
   ```

   Querying user info (checks `Redis` cache first, then falls back to `MySQL`):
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

2. Client Implementation (`client/client.go`)
   ```go
   // Create a root trace span
   ctx, span := gtrace.NewSpan(gctx.New(), "StartRequests")
   defer span.End()

   // Send an HTTP request carrying the trace context
   err = client.PostVar(ctx, "http://127.0.0.1:8000/user/insert", g.Map{
       "name": "john",
   }).Scan(&insertRes)
   ```

## Troubleshooting

1. **`MySQL` Connection Issues**:
   - Ensure `MySQL` is running: `docker ps | grep mysql`
   - Test connection: `docker exec -it mysql mysql -uroot -p12345678 -e "SELECT 1"`
   - Verify schema: `docker exec -it mysql mysql -uroot -p12345678 test -e "DESC user"`
2. **`Redis` Connection Issues**:
   - Ensure `Redis` is running: `docker ps | grep redis`
   - Test connectivity: `docker exec -it redis redis-cli ping`
   - Verify `server/server.go` imports `_ "github.com/gogf/gf/contrib/nosql/redis/v2"`
3. **Traces Not Appearing in `Jaeger`**:
   - Ensure `Jaeger` is running with ports `4318` and `16686` published: `docker ps | grep jaeger`
   - Verify `endpoint` is `localhost:4318` and `path` is `/v1/traces` in both `server/server.go` and `client/client.go`
4. **`HTTP` Issues**:
   - Check if the server is running on `:8000`: `curl "http://127.0.0.1:8000/user/query?id=1"`
   - Check server terminal logs for detailed error messages
