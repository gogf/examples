---
title: 'Standard Library slog with glog'
slug: '/examples/observability/slog'
keywords: ['GoFrame', 'GoFrame framework', 'observability', 'logging', 'glog', 'slog', 'log/slog', 'SlogHandler', 'NewSlogHandler', 'structured logging', 'distributed tracing', 'TraceId', 'HandlerStructure', 'HandlerJson', 'custom handler', 'log rotation', 'stack trace']
description: 'Demonstrates a complete runnable example of glog.NewSlogHandler and glog.SlogHandler introduced in GoFrame v2.10.5 to bridge Go standard library log/slog with GoFrame glog. Covers forwarding slog.New(glog.NewSlogHandler(g.Log())) and global slog.SetDefault takeover, complete level mapping, structured attributes and nested group flattening, slog.LogValuer redaction, automatic OpenTelemetry TraceId propagation, HandlerStructure and HandlerJson formatting, custom glog.Handler middleware collaboration, file log rotation, and accurate caller/stack restoration.'
hide_title: true
sidebar_position: 3
---

# Observability - Standard Library `slog` with `glog` Example

## Description

This example demonstrates how to use `glog.NewSlogHandler` (introduced in `GoFrame v2.10.5`) to bridge Go's standard library `log/slog` with GoFrame's `glog` logging component. It showcases:

- Forwarding structured `slog` logs via `slog.New(glog.NewSlogHandler(g.Log()))` and taking over global `slog.SetDefault`
- Complete `slog.Level` to `glog` level mapping (including `NOTI`), nested groups (`slog.Group` / `WithGroup`), and `slog.LogValuer` redaction
- Automatic `OpenTelemetry` `TraceId` propagation through `gtrace.NewSpan` and `*Context` logging methods
- Seamless collaboration with built-in `glog.HandlerStructure`, `glog.HandlerJson`, and custom `glog.Handler` middleware
- Full inheritance of `glog` file persistence, size-based log rotation with gzip compression, and accurate caller location & `-trimpath`-safe error stack restoration

## Directory Structure

```text
.
├── main.go          # Main program demonstrating all 4 integration scenarios
├── go.mod           # Go module file
└── go.sum           # Go module checksums
```

## Core API and Level Mapping

### Constructor

```go
// NewSlogHandler creates and returns a *glog.SlogHandler forwarding slog records to `logger`.
// Uses glog.DefaultLogger() if `logger` is omitted or nil.
func NewSlogHandler(logger ...*Logger) *SlogHandler
```

### `slog.Level` to `glog` Level Mapping

| `slog.Level` Range | `glog` Level Constant | Log Tag |
| --- | --- | --- |
| `< slog.LevelInfo` (e.g., `slog.LevelDebug`) | `glog.LEVEL_DEBU` | `[DEBU]` |
| `== slog.LevelInfo` | `glog.LEVEL_INFO` | `[INFO]` |
| `(slog.LevelInfo, slog.LevelWarn)` (e.g., `slog.LevelInfo+2`) | `glog.LEVEL_NOTI` | `[NOTI]` |
| `[slog.LevelWarn, slog.LevelError)` (e.g., `slog.LevelWarn`) | `glog.LEVEL_WARN` | `[WARN]` |
| `>= slog.LevelError` (e.g., `slog.LevelError`) | `glog.LEVEL_ERRO` | `[ERRO]` |

## Requirements

- [Go](https://golang.org/dl/) `1.25` or higher
- [GoFrame](https://goframe.org) `v2.10.6` (`v2.10.5` or higher required)

## Usage

This example has zero external dependencies and runs directly out of the box:

```bash
go run .
```

After running, Demo 4 also writes a date-formatted log file under `./logs` (e.g., `2026-12-18.log`).

## Example Output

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

## Implementation Details

1. **Basic Bridge and Global Takeover**:
   - Create a standard `*slog.Logger` via `slog.New(glog.NewSlogHandler(g.Log()))` and call `slog.SetDefault` so all default `slog` calls across your application and third-party packages flow through `glog`
   - Nested `slog.Group` and `WithGroup` keys flatten into `group.key` pairs, empty attributes are safely ignored, and types implementing `slog.LogValuer` resolve automatically before emission (ideal for redacting secrets)
2. **Trace Context and `TraceId` Propagation**:
   - Calling `*Context` methods (`InfoContext`, `WarnContext`, `ErrorContext`) passes `ctx` straight into the underlying `*glog.Logger`, automatically rendering the active `gtrace` `TraceId` and any configured `SetCtxKeys` values
3. **Structured Formatters and Custom `glog.Handler` Middleware**:
   - `glog.HandlerStructure` outputs clean `key=value` entries and automatically quotes/escapes values containing spaces, `=`, or newlines to prevent log forging
   - Chain custom middleware before `glog.HandlerJson` via `SetHandlers(customAuditHandler, glog.HandlerJson)` to enrich fields like `Prefix` or hook auditing/metrics while preserving JSON formatting
4. **File Log Rotation and Caller/Stack Restoration**:
   - Configure `Path`, `File`, `RotateSize`, `RotateBackupLimit`, and `RotateBackupCompress` in `glog.Config` to enable production-grade log rotation for `slog` output
   - `SlogHandler` uses `slog.Record.PC` to report the real user call site and anchor error stack traces cleanly, keeping internal `log/slog` frames out even in `-trimpath` builds

## Notes

1. Always use context-aware methods (`slog.InfoContext`, `slog.ErrorContext`, etc.) whenever you want `TraceId` and `CtxKeys` metadata propagated automatically
2. `SlogHandler.Enabled` dynamically checks the underlying `*glog.Logger` level configuration, so runtime `logger.SetLevel(...)` changes immediately take effect for `slog` callers
3. Both `WithAttrs` and `WithGroup` clone internal slices to return immutable derived handlers, making base `slog.Logger` instances safe to share concurrently across goroutines
