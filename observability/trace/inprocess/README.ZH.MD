---
title: 进程内服务 (HTTP导出器)
slug: /examples/observability/trace/inprocess
keywords: [链路跟踪, 进程内, GoFrame, otlphttp, OpenTelemetry, OTLP HTTP, Jaeger, Span, 上下文传播, gtrace, 分布式追踪, 可观测性, 链路导出器, 单进程追踪, 监控, 示例]
description: '演示在单进程应用中使用 GoFrame v2.10.6 和基于 OTLP HTTP 协议的 OpenTelemetry 导出器（otlphttp）实现分布式链路跟踪。本示例展示了对接本地 Jaeger OTLP HTTP 端点（localhost:4318 与 /v1/traces）的初始化配置、进程内嵌套函数调用的父子 Span 创建与管理、Trace 上下文传播以及数据聚合与错误处理，非常适合单体应用可观测性、本地开发调试以及仅支持 HTTP 协议的追踪收集场景。'
hide_title: true
sidebar_position: 1
---

# 链路跟踪 - 进程内服务 (HTTP导出器)

## 简介

本示例演示了如何使用 `GoFrame` 和基于 `HTTP` 的 `OpenTelemetry` 导出器（`otlphttp`）在进程内服务中实现分布式链路跟踪，主要展示：

- 使用 `otlphttp.Init` 对接本地 `Jaeger` 的 `OTLP HTTP` 端点（`localhost:4318`，路径 `/v1/traces`）
- 通过 `gtrace.NewSpan` 跟踪进程内嵌套函数调用和操作
- 在函数调用链中传播 `Trace` 上下文并形成父子 `Span` 层级关系
- 在 `Jaeger UI` 中可视化查看分布式链路跟踪信息

## 环境要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [Git](https://git-scm.com/downloads)
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本
- [GoFrame OpenTelemetry HTTP 跟踪模块](https://github.com/gogf/gf/tree/master/contrib/trace/otlphttp)（`github.com/gogf/gf/contrib/trace/otlphttp/v2`）

## 目录结构

```text
.
├── main.go         # 带 OTLP HTTP 链路跟踪的主应用程序
├── go.mod          # Go 模块文件
└── go.sum          # Go 模块校验和
```

## 功能特性

本示例展示了以下功能：

1. 基于 `OTLP HTTP` 导出器的分布式跟踪
   - 通过 `HTTP` 协议将链路数据导出到本地 `Jaeger` 或任意兼容 `OTLP HTTP` 的收集器
   - 自动批处理上报与优雅关闭（`shutdown(ctx)`）
   - 链路可视化查看

2. 函数调用跟踪
   - 函数进入/退出 `Span` 埋点
   - 通过 `context.Context` 传播父子 `Span` 上下文
   - 错误与空数据场景处理

3. 数据操作
   - 多数据源用户信息检索
   - 使用 `gutil.MapMerge` 合并聚合数据
   - 不存在用户的空值处理

## 前置条件

1. 使用 `Docker` 运行本地 `Jaeger` 实例（已暴露 `OTLP HTTP` 端口 `4318` 与 `UI` 端口 `16686`）：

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

## 使用说明

1. 安装依赖并运行应用程序：

   ```bash
   go mod tidy
   go run main.go
   ```

2. 查看跟踪：
   在浏览器中打开 `http://localhost:16686`，在 `Service` 下拉菜单中选择 `inprocess` 查看 `Jaeger UI` 中的链路跟踪信息。

## 实现说明

本示例演示了：

1. 用户数据操作调用链

   ```text
   GetUser(ctx, id)       // 检索并合并完整的用户数据
   ├── GetInfo(ctx, id)   // 获取基本用户信息
   ├── GetDetail(ctx, id) // 获取详细用户信息
   └── GetScores(ctx, id) // 获取用户成绩
   ```

2. 跟踪上下文流程

   ```go
   // 创建根 Span
   ctx, span := gtrace.NewSpan(ctx, "main")
   defer span.End()

   // 在子函数中创建子 Span 并传播上下文
   ctx, span := gtrace.NewSpan(ctx, "GetUser")
   defer span.End()
   ```

3. 不存在用户的处理

   ```go
   // 仅对 ID 为 100 的用户返回示例数据，其余返回 nil
   if id == 100 {
       return g.Map{
           "id":     100,
           "name":   "john",
           "gender": 1,
       }
   }
   return nil
   ```

4. 基于 `OTLP HTTP` 的跟踪导出配置

   ```go
   const (
       serviceName = "inprocess"      // 链路跟踪中显示的服务名称
       endpoint    = "localhost:4318" // 本地 Jaeger 的 OTLP HTTP 接收端点
       path        = "/v1/traces"     // 标准 OTLP HTTP 链路提交路径
   )

   // 初始化 OTLP HTTP 跟踪导出器
   shutdown, err := otlphttp.Init(serviceName, endpoint, path)
   if err != nil {
       g.Log().Fatal(ctx, err)
   }
   defer shutdown(ctx)
   ```

   > 若对接云厂商的链路追踪服务（如阿里云 `ARMS` 或 `OpenTelemetry Collector`），只需将 `endpoint` 和 `path` 替换为对应平台提供的 `OTLP HTTP` 地址与路径即可。

## 故障排除

1. 应用程序问题：
   - 检查依赖是否完整安装（执行 `go mod tidy`）
   - 验证终端是否打印了预期输出
   - 查看错误日志信息

2. 跟踪问题：
   - 验证 `Jaeger` 容器是否运行：`docker ps | grep jaeger`
   - 检查 `Jaeger UI` 是否可访问：`http://localhost:16686`
   - 确认配置中的 `endpoint` 为 `localhost:4318` 且 `path` 为 `/v1/traces`

3. `HTTP` 导出问题：
   - 检查本地 `4318` 端口是否被防火墙拦截或被其他进程占用
   - 确认程序结束前已调用 `defer shutdown(ctx)`，确保批处理缓冲区中的 `Span` 成功刷新上报
   - 查看终端输出的 `Shutdown tracerProvider` 日志消息

## 示例输出

对于不存在的用户 `ID 1`：

```json
{}
```

对于存在的用户 `ID 100`：

```json
{
    "chinese": 50,
    "email":   "john@goframe.org",
    "english": 60,
    "gender":  1,
    "id":      100,
    "math":    100,
    "name":    "john",
    "site":    "https://goframe.org"
}
```

## 最佳实践

1. 跟踪配置
   - 设置清晰且具有辨识度的 `serviceName`，便于在 `Jaeger UI` 中检索
   - 生产环境可根据吞吐量需求自定义 `TracerProvider` 采样策略，平衡性能与可观测性
   - 使用有意义的 `Span` 名称和属性标签

2. 错误处理
   - 在出现异常时通过 `span.RecordError(err)` 记录错误信息并设置合适的状态码
   - 结合 `GoFrame` 日志组件传递 `ctx`，自动关联 `TraceID`，保持日志与链路一致

3. 性能优化
   - 避免在高频循环中创建过多细粒度的 `Span`
   - 始终通过 `defer span.End()` 及时关闭 `Span`
   - 进程退出前务必执行 `shutdown(ctx)`，避免丢失最后一批待上报的链路数据
