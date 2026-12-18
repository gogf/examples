---
title: In-Process Service (HTTP Exporter)
slug: /examples/observability/trace/inprocess
keywords: [trace, inprocess, GoFrame, otlphttp, OpenTelemetry, OTLP HTTP, Jaeger, Span, context propagation, gtrace, distributed tracing, observability, trace exporter, single-process tracing, monitoring, example]
description: 'Demonstrates distributed tracing in single-process applications using GoFrame v2.10.6 and the OTLP HTTP-based OpenTelemetry exporter (otlphttp). This example showcases connecting to a local Jaeger OTLP HTTP endpoint (localhost:4318 and /v1/traces), creating and managing parent-child spans across nested in-process function calls, propagating trace context, and handling data aggregation and missing records for simplified observability.'
hide_title: true
sidebar_position: 1
---

# Tracing - In-Process Service (HTTP Exporter)

## Description

This example demonstrates how to implement distributed tracing in in-process services using `GoFrame` and the HTTP-based `OpenTelemetry` exporter (`otlphttp`). It shows how to:

- Configure `otlphttp.Init` to connect to a local `Jaeger` `OTLP HTTP` endpoint (`localhost:4318`, path `/v1/traces`)
- Trace nested in-process function calls and operations with `gtrace.NewSpan`
- Propagate `Trace` context across function calls to build parent-child `Span` hierarchies
- Visualize distributed traces in the `Jaeger UI`

## Requirements

- [Go](https://golang.org/dl/) `1.25.0` or higher
- [Git](https://git-scm.com/downloads)
- [GoFrame](https://goframe.org) `v2.10.6` or higher
- [GoFrame OpenTelemetry HTTP Tracing](https://github.com/gogf/gf/tree/master/contrib/trace/otlphttp) (`github.com/gogf/gf/contrib/trace/otlphttp/v2`)

## Structure

```text
.
├── main.go         # Main application with OTLP HTTP-based tracing
├── go.mod          # Go module file
└── go.sum          # Go module checksums
```

## Features

The example showcases the following features:

1. Distributed Tracing with `OTLP HTTP` Exporter
   - Exports trace data over `HTTP` to local `Jaeger` or any `OTLP HTTP`-compatible collector
   - Automatic batched export with graceful shutdown (`shutdown(ctx)`)
   - Visual trace inspection

2. Function Call Tracing
   - Function entry/exit `Span` instrumentation
   - Parent-child `Span` context propagation via `context.Context`
   - Error and empty-data handling

3. Data Operations
   - Multi-source user data retrieval
   - Data aggregation using `gutil.MapMerge`
   - Empty-value handling for non-existent users

## Prerequisites

1. Run a local `Jaeger` instance with `Docker` (exposing `OTLP HTTP` port `4318` and `UI` port `16686`):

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

## Usage

1. Install dependencies and run the application:

   ```bash
   go mod tidy
   go run main.go
   ```

2. View traces:
   Open `http://localhost:16686` in your browser and select `inprocess` in the `Service` dropdown to inspect traces in the `Jaeger UI`.

## Implementation Details

The example demonstrates:

1. User Data Operations Call Chain

   ```text
   GetUser(ctx, id)       // Retrieves and merges complete user data
   ├── GetInfo(ctx, id)   // Gets basic user information
   ├── GetDetail(ctx, id) // Gets detailed user information
   └── GetScores(ctx, id) // Gets user scores
   ```

2. Trace Context Flow

   ```go
   // Create root span
   ctx, span := gtrace.NewSpan(ctx, "main")
   defer span.End()

   // Create child span in sub-function and propagate context
   ctx, span := gtrace.NewSpan(ctx, "GetUser")
   defer span.End()
   ```

3. Handling Non-Existent Users

   ```go
   // Return sample data only for user ID 100; return nil otherwise
   if id == 100 {
       return g.Map{
           "id":     100,
           "name":   "john",
           "gender": 1,
       }
   }
   return nil
   ```

4. `OTLP HTTP`-Based Trace Export Configuration

   ```go
   const (
       serviceName = "inprocess"      // Service name displayed in tracing UI
       endpoint    = "localhost:4318" // Local Jaeger OTLP HTTP receiver endpoint
       path        = "/v1/traces"     // Standard OTLP HTTP traces URL path
   )

   // Initialize OTLP HTTP trace exporter
   shutdown, err := otlphttp.Init(serviceName, endpoint, path)
   if err != nil {
       g.Log().Fatal(ctx, err)
   }
   defer shutdown(ctx)
   ```

   > When integrating with a managed cloud tracing backend (such as Alibaba Cloud `ARMS` or an `OpenTelemetry Collector`), replace `endpoint` and `path` with the `OTLP HTTP` host and URL path provided by your platform.

## Troubleshooting

1. Application Issues:
   - Ensure dependencies are installed cleanly (`go mod tidy`)
   - Verify expected output is printed in the terminal
   - Check error log messages

2. Tracing Issues:
   - Verify `Jaeger` is running: `docker ps | grep jaeger`
   - Check `Jaeger UI` accessibility: `http://localhost:16686`
   - Confirm `endpoint` is set to `localhost:4318` and `path` is `/v1/traces`

3. `HTTP` Export Issues:
   - Verify port `4318` is not blocked by a firewall or occupied by another process
   - Ensure `defer shutdown(ctx)` executes before exit so buffered spans are flushed
   - Review `Shutdown tracerProvider` log output in the terminal

## Example Output

For non-existent user `ID 1`:

```json
{}
```

For existing user `ID 100`:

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

## Best Practices

1. Trace Configuration
   - Choose a clear, identifiable `serviceName` for easy filtering in `Jaeger UI`
   - Customize `TracerProvider` sampling strategies in production to balance throughput and observability
   - Use descriptive `Span` names and attributes

2. Error Handling
   - Record errors with `span.RecordError(err)` and set appropriate span status codes on failures
   - Pass `ctx` to `GoFrame` logging calls to automatically correlate `TraceID` between logs and traces

3. Performance Optimization
   - Avoid creating excessive fine-grained spans inside tight loops
   - Always close spans promptly with `defer span.End()`
   - Always invoke `shutdown(ctx)` before process termination so the final batch of spans is not lost
