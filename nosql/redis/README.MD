---
title: Redis
slug: /examples/nosql/redis
keywords: [nosql, redis, go-redis, cache, database, goframe, gcfg, yaml config, connectivity check, ping, set, get, docker, key-value, example]
description: 'Demonstrates integrating Redis in a GoFrame application using GoFrame configuration management (g.Cfg()) and the github.com/redis/go-redis/v9 client. Covers loading address and password settings from config.yaml, initializing the Redis client with gctx context, verifying connectivity via PING, and performing basic SET/GET operations with logging.'
hide_title: true
sidebar_position: 1
---

# GoFrame Redis Example

This example demonstrates how to use `Redis` with the `GoFrame` framework.

## Overview

This example shows:
1. How to manage `Redis` connection settings in `config.yaml` using `g.Cfg()`
2. How to initialize a `github.com/redis/go-redis/v9` client and verify connectivity with `PING`
3. How to perform basic `Redis` key-value operations (`SET` / `GET`) with `GoFrame` logging

## Requirements

- [Go](https://golang.org/dl/) `1.25.0` or higher
- [GoFrame](https://goframe.org) `v2.10.6` or higher
- `Redis` server

## Code Structure

- `main.go`: Contains `RedisConfig` loading, `NewRedisClient` initialization, and basic `SET`/`GET` operations
- `config.yaml`: `Redis` connection configuration file
- `go.mod`: The `Go` module dependency file

## Features

1. Automatic struct scanning from `YAML` configuration via `g.Cfg().MustGet(ctx, "redis").Scan(&config)`
2. `go-redis/v9` client creation with startup `Ping` connectivity verification
3. Context-aware operations using `gctx.GetInitCtx()` for cancellation and timeout propagation
4. Clean error handling (`gerror`) and logging (`g.Log()`)

## Configuration

The `Redis` configuration is stored in `config.yaml`:

```yaml
redis:
  address: "127.0.0.1:6379"
  password:
```

You can modify these settings according to your `Redis` server configuration.

## Running Redis with Docker

If you don't have `Redis` installed locally, you can quickly start a `Redis` instance using `Docker`:

```bash
# Run Redis container
docker run --name redis-test -p 6379:6379 -d redis:latest

# Verify the container is running
docker ps

# If you need to stop the container later
docker stop redis-test

# If you need to remove the container
docker rm redis-test
```

For `Redis` with password authentication:

```bash
# Run Redis with password
docker run --name redis-test -p 6379:6379 -d redis:latest redis-server --requirepass your_password

# Remember to update config.yaml accordingly:
# redis:
#   address: "127.0.0.1:6379"
#   password: "your_password"
```

## Running the Example

1. Make sure your `Redis` server is running
2. Update `config.yaml` if needed
3. Run the example:

```bash
go run main.go
```

## Notes

- This example uses the `github.com/redis/go-redis/v9` client directly alongside `GoFrame`'s configuration and logging components.
- If you prefer `GoFrame`'s unified `g.Redis()` singleton component (with automatic `OpenTelemetry` tracing and `ORM` cache integration), import the official adapter `github.com/gogf/gf/contrib/nosql/redis/v2` (which also requires `Go 1.25.0` or higher).

## Further Reading

For more advanced `Redis` usage, refer to [github.com/redis/go-redis](https://github.com/redis/go-redis) and the official `GoFrame` adapter [contrib/nosql/redis](https://github.com/gogf/gf/tree/master/contrib/nosql/redis).
