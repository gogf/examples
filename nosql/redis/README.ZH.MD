---
title: Redis
slug: /examples/nosql/redis
keywords: [nosql, redis, go-redis, 缓存, cache, database, 数据库, goframe, gcfg, yaml配置, 连接测试, ping, set, get, docker, 示例]
description: '演示在 GoFrame 应用中结合配置组件 g.Cfg() 与第三方客户端 github.com/redis/go-redis/v9 连接并操作 Redis。本示例展示了从 config.yaml 读取地址与密码配置、使用 gctx 上下文初始化 Redis 客户端、执行 PING 连通性检查以及完成基础 SET/GET 键值读写与日志输出的完整流程。'
hide_title: true
sidebar_position: 1
---

# GoFrame Redis 示例

此示例演示了如何在 `GoFrame` 框架中使用 `Redis`。

## 概述

本示例展示了：
1. 如何使用 `YAML` 配置文件（`config.yaml`）配合 `g.Cfg()` 管理 `Redis` 连接配置
2. 如何使用 `github.com/redis/go-redis/v9` 初始化 `Redis` 客户端并通过 `PING` 检查连通性
3. 基本的 `Redis` 键值读写操作（`SET` / `GET`）与日志输出

## 环境要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本
- `Redis` 服务器

## 代码结构

- `main.go`：包含 `RedisConfig` 配置解析、`NewRedisClient` 客户端初始化及基础 `SET`/`GET` 演示逻辑
- `config.yaml`：`Redis` 连接配置文件
- `go.mod`：`Go` 模块依赖定义文件

## 功能特性

1. 通过 `GoFrame` 的 `g.Cfg().MustGet(ctx, "redis").Scan(&config)` 自动映射配置结构体
2. 使用 `go-redis/v9` 创建客户端并在初始化阶段执行 `Ping` 连接校验
3. 所有操作均传入 `context.Context`（`gctx.GetInitCtx()`），便于超时与取消控制
4. 完整的错误处理（`gerror`）与结构化日志输出（`g.Log()`）

## 配置说明

`Redis` 配置存储在 `config.yaml` 文件中：

```yaml
redis:
  address: "127.0.0.1:6379"
  password:
```

您可以根据自己的 `Redis` 服务器配置修改这些设置。

## 使用 Docker 运行 Redis

如果您本地没有安装 `Redis`，可以使用 `Docker` 快速启动一个 `Redis` 实例：

```bash
# 运行 Redis 容器
docker run --name redis-test -p 6379:6379 -d redis:latest

# 验证容器是否正在运行
docker ps

# 如果需要停止容器
docker stop redis-test

# 如果需要删除容器
docker rm redis-test
```

如果需要带密码认证的 `Redis`：

```bash
# 运行带密码的 Redis
docker run --name redis-test -p 6379:6379 -d redis:latest redis-server --requirepass your_password

# 记得相应地更新 config.yaml：
# redis:
#   address: "127.0.0.1:6379"
#   password: "your_password"
```

## 运行示例

1. 确保 `Redis` 服务器正在运行
2. 根据需要更新 `config.yaml`
3. 运行示例：

```bash
go run main.go
```

## 注意事项

- 本示例直接使用 `github.com/redis/go-redis/v9` 客户端配合 `GoFrame` 的配置与日志组件。
- 如果需要使用 `GoFrame` 统一封装的 `g.Redis()` 单例组件（支持 `OpenTelemetry` 自动链路追踪和 `ORM` 缓存集成），可同时引入官方适配包 `github.com/gogf/gf/contrib/nosql/redis/v2`（同样要求 `Go 1.25.0` 或更高版本）。

## 更多参考

更多 `Redis` 客户端用法请参考第三方组件 [github.com/redis/go-redis](https://github.com/redis/go-redis) 以及 `GoFrame` 官方 [contrib/nosql/redis](https://github.com/gogf/gf/tree/master/contrib/nosql/redis)。
