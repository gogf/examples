// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package main demonstrates bridging Go's standard library log/slog with GoFrame's glog
// via glog.NewSlogHandler (introduced in GoFrame v2.10.5).
// It showcases:
// 1. Forwarding slog structured logs and global slog.SetDefault to g.Log()
// 2. Level mapping (Debug/Info/Notice/Warn/Error), groups, WithAttrs, and slog.LogValuer
// 3. Automatic OpenTelemetry Trace ID propagation via gtrace.NewSpan & InfoContext
// 4. Collaboration with glog.HandlerStructure, glog.HandlerJson, and custom glog.Handler middleware
// 5. File logging with rotation plus accurate caller location and error stack restoration
package main

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gtrace"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/glog"
)

// secretToken implements slog.LogValuer to prevent leaking sensitive credentials in logs.
type secretToken string

func (s secretToken) LogValue() slog.Value {
	if len(s) <= 4 {
		return slog.StringValue("****")
	}
	return slog.StringValue(string(s[:2]) + "****" + string(s[len(s)-2:]))
}

func main() {
	ctx := gctx.New()

	demoBasicAndGlobalDefault(ctx)
	demoTraceContextPropagation(ctx)
	demoHandlersAndMiddleware(ctx)
	demoFileRotationAndCaller(ctx)
}

// 1. Bridge slog to g.Log(), take over slog.SetDefault, and showcase levels, groups, and LogValuer.
func demoBasicAndGlobalDefault(ctx context.Context) {
	fmt.Println("=== 1. Basic Bridge & Global slog.SetDefault ===")

	logger := g.Log()
	logger.SetLevel(glog.LEVEL_ALL)

	slogger := slog.New(glog.NewSlogHandler(logger))
	slog.SetDefault(slogger)

	slog.DebugContext(ctx, "debug event", slog.String("module", "auth"))
	slog.InfoContext(ctx, "user login",
		slog.Group("user", slog.Int("id", 1001), slog.String("name", "alice")),
		slog.Any("token", secretToken("sk_live_9876543210")),
	)
	// slog.LevelInfo+2 maps to glog LEVEL_NOTI ([NOTI]).
	slog.Default().Log(ctx, slog.LevelInfo+2, "notice milestone", slog.String("stage", "ready"))
	slog.WarnContext(ctx, "high memory usage", slog.Int("percent", 88))

	// Derived logger with persistent attributes and group prefix.
	reqLogger := slogger.With("app", "demo").WithGroup("req").With("id", "req-42")
	reqLogger.InfoContext(ctx, "request handled", slog.String("path", "/api/v1/orders"))
	fmt.Println()
}

// 2. Propagate OpenTelemetry trace context so glog automatically prints the Trace ID.
func demoTraceContextPropagation(ctx context.Context) {
	fmt.Println("=== 2. Trace Context Propagation ===")

	ctx, span := gtrace.NewSpan(ctx, "OrderService.Create")
	defer span.End()

	slogger := slog.New(glog.NewSlogHandler(g.Log()))
	slogger.InfoContext(ctx, "order created",
		slog.String("order_id", "ORD-2026-001"),
		slog.Int("amount_cents", 9900),
	)
	fmt.Println()
}

// 3. Combine glog.NewSlogHandler with HandlerStructure, HandlerJson, and custom glog.Handler middleware.
func demoHandlersAndMiddleware(ctx context.Context) {
	fmt.Println("=== 3. Structured, JSON & Custom glog.Handler Collaboration ===")

	// 3a. Built-in key=value structured handler (safely quotes spaces and escapes newlines).
	structLogger := glog.New()
	structLogger.SetLevel(glog.LEVEL_ALL)
	structLogger.SetHandlers(glog.HandlerStructure)

	slog.New(glog.NewSlogHandler(structLogger)).InfoContext(ctx, "structured event",
		slog.String("client", "mobile app"),
		slog.Group("order", slog.String("id", "ORD-100"), slog.String("note", "line1\nline2")),
	)

	// 3b. Custom glog.Handler middleware chained before glog.HandlerJson.
	customAuditHandler := func(ctx context.Context, in *glog.HandlerInput) {
		if in.Prefix == "" {
			in.Prefix = "billing-svc"
		}
		in.Next(ctx)
	}

	jsonLogger := glog.New()
	jsonLogger.SetLevel(glog.LEVEL_ALL)
	jsonLogger.SetCtxKeys("tenant_id")
	jsonLogger.SetHandlers(customAuditHandler, glog.HandlerJson)

	ctxWithTenant := context.WithValue(ctx, gctx.StrKey("tenant_id"), "tenant-acme")
	slog.New(glog.NewSlogHandler(jsonLogger)).InfoContext(ctxWithTenant, "invoice paid",
		slog.String("invoice_id", "INV-2026-088"),
		slog.String("currency", "USD"),
	)
	fmt.Println()
}

// 4. File output with rotation config, accurate caller info, and clean error stack trace.
func demoFileRotationAndCaller(ctx context.Context) {
	fmt.Println("=== 4. File Rotation, Caller Location & Error Stack ===")

	cfg := glog.DefaultConfig()
	cfg.Path = "./logs"
	cfg.File = "{Y-m-d}.log"
	cfg.Level = glog.LEVEL_ALL
	cfg.Flags = glog.F_TIME_STD | glog.F_FILE_SHORT | glog.F_CALLER_FN
	cfg.StdoutPrint = true
	cfg.StStatus = 1
	cfg.RotateSize = 10 * 1024 * 1024 // Rotate at 10MB
	cfg.RotateBackupLimit = 7         // Keep up to 7 rotated backups
	cfg.RotateBackupCompress = 5      // Gzip compression level (1-9)

	fileLogger := glog.New()
	if err := fileLogger.SetConfig(cfg); err != nil {
		g.Log().Fatal(ctx, err)
	}

	slogger := slog.New(glog.NewSlogHandler(fileLogger))
	slogger.InfoContext(ctx, "persisted info log with caller info", slog.String("dest", "./logs"))
	slogger.ErrorContext(ctx, "payment gateway timeout", slog.String("provider", "stripe"))
}
