---
title: 访问限流
slug: /examples/httpserver/rate-limit
keywords: [http, 服务器, 限流, 中间件, goframe, ghttp, 令牌桶, token bucket, rate limiter, golang.org/x/time/rate, http 429, 流量控制, 接口保护, 规范路由, 参数校验, 示例]
description: '演示在 GoFrame HTTP 服务器中使用 golang.org/x/time/rate 令牌桶算法实现单机全局访问限流中间件。本示例展示了全局限流中间件注册、每秒 10 次请求且突发容量为 1 的速率控制、超限时返回 HTTP 429 Too Many Requests 状态码，以及结合 GoFrame 规范路由绑定和参数校验构建 /hello 接口的完整用法。'
hide_title: true
sidebar_position: 2
---

# HTTP 服务器限流

## 介绍

本示例展示了如何在 `GoFrame` 的 `HTTP` 服务器中实现单机访问限流。它使用标准扩展库 `golang.org/x/time/rate` 提供的令牌桶算法构建全局中间件，保护 `API` 端点免受过多请求的影响。

示例包含以下核心内容：
- 一个简单的 `GET /hello` 接口，接收必填的 `name` 参数并返回问候信息
- 一个全局限流中间件，将请求速率限制为每秒 `10` 次（突发容量为 `1`）
- 超出速率限制时返回 `HTTP 429`（`Too Many Requests`）并中断后续处理

## 环境要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [Git](https://git-scm.com/downloads)
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本

## 目录结构

- `go.mod`：`Go` 模块文件
- `main.go`：主程序入口，包含限流中间件、路由注册和接口处理器实现

## 功能特性

- 基于 `golang.org/x/time/rate` 的单机内存令牌桶限流
- 可配置的请求速率（`rate.Limit`）与突发容量（`burst`）
- 通过 `s.Use` 注册的全局中间件拦截机制
- 使用 `GoFrame` 规范路由与 `g.Meta` 元数据定义接口
- 基于 `v:"required"` 标签的内置参数校验
- 超限时返回标准的 `HTTP 429` 状态码

## 使用说明

1. 启动服务器：
   ```bash
   go run main.go
   ```

2. 服务器默认监听 `http://127.0.0.1:8080`（源码中通过 `s.SetPort(8080)` 指定端口）。

3. 测试限流效果：
   ```bash
   # 发送单次正常请求
   curl "http://127.0.0.1:8080/hello?name=world"

   # 快速连续发送多次请求触发限流（部分请求将返回 HTTP 429）
   for i in {1..20}; do curl -i "http://127.0.0.1:8080/hello?name=world"; echo; done
   ```

## 实现细节

本示例的限流机制由以下部分组成：
1. 使用 `rate.NewLimiter(rate.Limit(10), 1)` 创建全局单机令牌桶限流器，允许每秒 `10` 个请求，突发容量为 `1`。
2. 在自定义中间件 `Limiter(r *ghttp.Request)` 中调用 `limiter.Allow()` 判断是否放行；未获取到令牌时调用 `r.Response.WriteStatusExit(429)` 与 `r.ExitAll()` 立即终止请求。
3. 通过 `s.Use(Limiter, ghttp.MiddlewareHandlerResponse)` 将限流中间件注册在全局响应处理中间件之前，并绑定 `Hello` 控制器处理 `/hello` 路由。

## 注意事项

- 本示例实现的是**单机全局内存限流**，对所有客户端共享同一个令牌桶实例。
- 限流状态仅保存在内存中，不具备持久化能力，服务重启后状态会重置。
- 可通过调整 `rate.NewLimiter` 的速率和突发容量参数来适配不同的流量限制需求。
- 在多实例部署的生产环境中，如需实现按 `IP`/按用户限流或跨节点共享配额，请结合 `Redis` 等存储实现分布式限流方案。
