---
title: '标准库slog集成glog'
slug: '/examples/observability/slog'
keywords: ['GoFrame', 'GoFrame框架', '可观测性', '日志组件', 'glog', 'slog', 'log/slog', 'SlogHandler', 'NewSlogHandler', '结构化日志', '链路追踪', 'TraceId', 'HandlerStructure', 'HandlerJson', '自定义Handler', '日志轮转', '调用栈']
description: '演示 GoFrame v2.10.5 新增的标准库 log/slog 桥接处理器 glog.NewSlogHandler 与 glog.SlogHandler 的完整可运行示例。涵盖将标准库 slog.New(glog.NewSlogHandler(g.Log())) 与全局 slog.SetDefault 无缝转发至 GoFrame glog，展示日志级别完整映射、结构化属性与嵌套分组展开、slog.LogValuer 敏感信息脱敏、OpenTelemetry 链路追踪 TraceId 自动透传、HandlerStructure 与 HandlerJson 格式化输出、自定义 glog.Handler 中间件协作，以及文件日志轮转和精确调用位置与错误调用栈还原。'
hide_title: true
sidebar_position: 3
---

# 可观测性 - 标准库 `slog` 集成 `glog` 示例

## 简介

本示例演示了如何使用 `GoFrame v2.10.5` 新增的标准库 `log/slog` 桥接处理器 `glog.NewSlogHandler`，将 `Go` 标准库及第三方库通过 `log/slog` 输出的结构化日志统一转发至 `GoFrame` 的 `glog` 日志组件。主要展示：

- 通过 `slog.New(glog.NewSlogHandler(g.Log()))` 与 `slog.SetDefault` 统一接管标准库 `slog` 日志
- `slog.Level` 到 `glog` 级别的完整映射（含 `NOTI` 级别）、嵌套分组（`slog.Group` / `WithGroup`）与 `slog.LogValuer` 脱敏解析
- 通过 `gtrace.NewSpan` 与 `*Context` 日志方法自动透传 `OpenTelemetry` 链路追踪 `TraceId`
- 与内置 `glog.HandlerStructure`、`glog.HandlerJson` 及自定义 `glog.Handler` 中间件协同工作
- 无缝继承 `glog` 的文件持久化、按大小滚动切分压缩（日志轮转）、精确调用位置与 `-trimpath` 兼容的错误调用栈还原

## 目录结构

```text
.
├── main.go          # 主程序，包含 4 个独立功能演示
├── go.mod           # Go 模块文件
└── go.sum           # Go 模块校验和
```

## 核心 API 与级别映射

### 构造函数

```go
// 创建并返回将 slog 记录转发至指定 logger 的 *glog.SlogHandler。
// 未传参或传入 nil 时，默认使用 glog.DefaultLogger()。
func NewSlogHandler(logger ...*Logger) *SlogHandler
```

### `slog.Level` 与 `glog` 级别映射表

| `slog.Level` 范围 | `glog` 级别常量 | 日志输出标识 |
| --- | --- | --- |
| `< slog.LevelInfo`（如 `slog.LevelDebug`） | `glog.LEVEL_DEBU` | `[DEBU]` |
| `== slog.LevelInfo` | `glog.LEVEL_INFO` | `[INFO]` |
| `(slog.LevelInfo, slog.LevelWarn)`（如 `slog.LevelInfo+2`） | `glog.LEVEL_NOTI` | `[NOTI]` |
| `[slog.LevelWarn, slog.LevelError)`（如 `slog.LevelWarn`） | `glog.LEVEL_WARN` | `[WARN]` |
| `>= slog.LevelError`（如 `slog.LevelError`） | `glog.LEVEL_ERRO` | `[ERRO]` |

## 环境要求

- [Go](https://golang.org/dl/) `1.25` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6`（需 `v2.10.5` 及以上版本）

## 使用说明

本示例无需任何外部依赖，直接在当前目录运行即可：

```bash
go run .
```

运行完成后，示例 4 会在当前目录下的 `./logs` 中生成按日期命名的日志文件（如 `2026-12-18.log`）。

## 示例输出

```text
=== 1. Basic Bridge & Global slog.SetDefault ===
2026-12-18T17:16:09.768+08:00 [DEBU] {a8d876aa5e4ef2184329de6ea4ee7a07} debug event module auth
2026-12-18T17:16:09.768+08:00 [INFO] {a8d876aa5e4ef2184329de6ea4ee7a07} user login user.id 1001 user.name alice token sk****10
2026-12-18T17:16:09.768+08:00 [NOTI] {a8d876aa5e4ef2184329de6ea4ee7a07} notice milestone stage ready
2026-12-18T17:16:09.768+08:00 [WARN] {a8d876aa5e4ef2184329de6ea4ee7a07} high memory usage percent 88
2026-12-18T17:16:09.768+08:00 [INFO] {a8d876aa5e4ef2184329de6ea4ee7a07} request handled app demo req.id req-42 req.path /api/v1/orders

=== 2. Trace Context Propagation ===
2026-12-18T17:16:09.768+08:00 [INFO] {a8d876aa5e4ef2184329de6ea4ee7a07} order created order_id ORD-2026-001 amount_cents 9900

=== 3. Structured, JSON & Custom glog.Handler Collaboration ===
Time=2026-12-18T17:16:09.768+08:00 TraceId=a8d876aa5e4ef2184329de6ea4ee7a07 Level=INFO Content="structured event" client="mobile app" order.id=ORD-100 order.note="line1\nline2"
{"Content":"invoice paid invoice_id INV-2026-088 currency USD","CtxStr":"tenant-acme","Level":"INFO","Prefix":"billing-svc","Time":"2026-12-18T17:16:09.768+08:00","TraceId":"a8d876aa5e4ef2184329de6ea4ee7a07","tenant_id":"tenant-acme"}

=== 4. File Rotation, Caller Location & Error Stack ===
2026-12-18T17:16:09.769+08:00 [INFO] {a8d876aa5e4ef2184329de6ea4ee7a07} [main.demoFileRotationAndCaller] main.go:143: persisted info log with caller info dest ./logs
2026-12-18T17:16:09.769+08:00 [ERRO] {a8d876aa5e4ef2184329de6ea4ee7a07} [main.demoFileRotationAndCaller] main.go:144: payment gateway timeout provider stripe
Stack:
1.  main.demoFileRotationAndCaller
    .../observability/slog/main.go:144
2.  main.main
    .../observability/slog/main.go:44
```

## 实现说明

1. **基础桥接与全局接管**：
   - 使用 `slog.New(glog.NewSlogHandler(g.Log()))` 创建标准库 `*slog.Logger`，调用 `slog.SetDefault` 后，整个进程中基于默认 `slog` 的日志均会经由 `glog` 输出
   - 嵌套分组与 `WithGroup` 会自动展开为 `group.key` 形式的键值对，空属性会被安全忽略，实现 `slog.LogValuer` 接口的自定义类型会在输出前自动调用 `LogValue()` 进行脱敏转换
2. **链路上下文与 `TraceId` 透传**：
   - 调用 `InfoContext` / `WarnContext` / `ErrorContext` 等带 `context.Context` 的方法时，`SlogHandler.Handle` 会将 `ctx` 原样传给底层 `*glog.Logger`，从而自动提取 `gtrace` 链路 `TraceId` 以及 `SetCtxKeys` 配置的上下文字段
3. **格式化处理器与自定义 `glog.Handler` 中间件协作**：
   - `glog.HandlerStructure` 会按 `key=value` 格式输出，并自动为包含空格、等号或换行符的值加引号与转义，防止日志注入
   - 可在 `SetHandlers(customAuditHandler, glog.HandlerJson)` 中串联自定义 `glog.Handler`，统一注入 `Prefix`、执行审计或告警，再交由 `glog.HandlerJson` 输出结构化 `JSON`
4. **文件轮转与精确调用栈还原**：
   - 通过 `glog.Config` 配置 `Path`、`File`、`RotateSize`、`RotateBackupLimit` 与 `RotateBackupCompress` 即可让 `slog` 日志具备生产级滚动切分能力
   - `SlogHandler` 基于 `slog.Record.PC` 还原真实业务调用位置并锚定错误调用栈，即便在 `-trimpath` 构建环境下也能准确过滤掉 `log/slog` 内部栈帧

## 注意事项

1. 若希望日志自动携带链路追踪 `TraceId` 或 `CtxKeys` 上下文信息，请始终使用带 `Context` 后缀的方法（如 `slog.InfoContext`、`slog.ErrorContext`），不要使用不传 `ctx` 的 `slog.Info`
2. `SlogHandler.Enabled` 会动态读取底层 `*glog.Logger` 的日志级别配置，因此运行时调用 `logger.SetLevel(...)` 修改级别会立即对 `slog` 生效
3. `WithAttrs` 与 `WithGroup` 均通过克隆切片返回不可变派生处理器，可安全地在多协程中并发复用基础 `slogger`
