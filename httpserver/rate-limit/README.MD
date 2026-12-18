---
title: Rate Limit
slug: /examples/httpserver/rate-limit
keywords: [http, server, rate limit, middleware, goframe, ghttp, token bucket, rate limiter, golang.org/x/time/rate, http 429, traffic control, api protection, router binding, validation, example]
description: 'Demonstrates implementing a single-instance global rate limiting middleware in a GoFrame HTTP server using the token bucket algorithm from golang.org/x/time/rate. Covers global middleware registration, configuring 10 requests per second with a burst size of 1, returning HTTP 429 Too Many Requests when exceeded, and binding a validated /hello endpoint.'
hide_title: true
---

# HTTP Server Rate Limit

## Description

This example demonstrates how to implement single-instance rate limiting in an `HTTP` server using `GoFrame`. It showcases how to protect API endpoints from excessive requests with a global middleware built on the token bucket algorithm from `golang.org/x/time/rate`.

The example implements:
- A simple `GET /hello` endpoint that accepts a required `name` parameter and returns a greeting message
- A global rate limiting middleware that restricts requests to `10` per second (with a burst size of `1`)
- Proper handling when the rate limit is exceeded by returning `HTTP 429` (`Too Many Requests`) and aborting further execution

## Requirements

- [Go](https://golang.org/dl/) `1.25.0` or higher
- [Git](https://git-scm.com/downloads)
- [GoFrame](https://goframe.org) `v2.10.6` or higher

## Structure

- `go.mod`: The `Go` module file
- `main.go`: The main application entry point containing the rate limiting middleware, route registration, and endpoint handler

## Features

- Single-instance in-memory token bucket rate limiting via `golang.org/x/time/rate`
- Configurable request rate (`rate.Limit`) and burst size (`burst`)
- Global middleware interception registered with `s.Use`
- Structured route binding using `GoFrame`'s `g.Meta` metadata
- Built-in request validation with `v:"required"` struct tags
- Standard `HTTP 429` status code returned when requests exceed the limit

## Usage

1. Run the example:
   ```bash
   go run main.go
   ```

2. The server starts listening at `http://127.0.0.1:8080` (configured via `s.SetPort(8080)` in `main.go`).

3. Test the rate limiting:
   ```bash
   # Normal request
   curl "http://127.0.0.1:8080/hello?name=world"

   # Send multiple requests quickly to trigger rate limiting (excess requests receive HTTP 429)
   for i in {1..20}; do curl -i "http://127.0.0.1:8080/hello?name=world"; echo; done
   ```

## Implementation Details

The rate limiting mechanism consists of:
1. Creating a global in-memory token bucket limiter with `rate.NewLimiter(rate.Limit(10), 1)`, allowing `10` requests per second with a burst size of `1`.
2. Calling `limiter.Allow()` inside the `Limiter(r *ghttp.Request)` middleware; when denied, calling `r.Response.WriteStatusExit(429)` and `r.ExitAll()` to immediately reject the request.
3. Registering `Limiter` ahead of `ghttp.MiddlewareHandlerResponse` via `s.Use(Limiter, ghttp.MiddlewareHandlerResponse)` and binding the `Hello` controller for `/hello`.

## Notes

- This example implements a **single-instance global in-memory limiter** shared across all clients.
- Rate limit state is stored only in memory and resets when the server restarts.
- Adjust the rate and burst arguments passed to `rate.NewLimiter` to tune traffic thresholds.
- For multi-instance production deployments or per-IP / per-user quotas, consider implementing a distributed rate limiter backed by `Redis` or an API gateway.
