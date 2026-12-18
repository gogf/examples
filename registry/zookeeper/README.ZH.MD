---
title: 'ZooKeeper'
slug: '/examples/registry/zookeeper'
keywords: ['GoFrame', 'GoFrame框架', '注册中心', 'ZooKeeper', '服务发现', '服务注册', 'gsvc', 'contrib/registry/zookeeper', 'WithRootPath', 'WithDigestACL', '临时节点', 'HTTP服务发现', 'gRPC服务发现', 'grpcx', '负载均衡', '微服务']
description: '演示在 GoFrame v2.10.6 中集成 Apache ZooKeeper 服务注册中心实现分布式服务注册与发现。涵盖 HTTP（ghttp/gclient）与 gRPC（grpcx）完整服务端与客户端示例，演示 zookeeper.New、WithRootPath 自定义命名空间根路径、WithDigestACL 摘要访问控制列表、临时节点（Ephemeral ZNode）会话保活与断线自动重注册、多实例端点合并及基于 Watch 的实时节点变更监听。'
hide_title: true
sidebar_position: 1
---

# 注册中心 - `ZooKeeper` 集成

## 简介

本示例演示了如何在 `GoFrame` 应用程序中通过 `github.com/gogf/gf/contrib/registry/zookeeper/v2` 集成 `Apache ZooKeeper` 服务注册中心。主要展示：

- 使用 `zookeeper.New` 初始化 `ZooKeeper` 注册中心并对接 `gsvc.Registry` 接口
- 使用 `zookeeper.WithRootPath` 自定义服务注册根路径（命名空间）
- 使用 `zookeeper.WithDigestACL` 为新建 `ZNode` 配置摘要访问控制列表（Digest ACL）
- `HTTP` 服务（`ghttp` / `gclient` + `gsel` 轮询负载均衡）的自动注册与服务发现
- `gRPC` 服务（`grpcx`）的自动注册、服务发现与 `RPC` 调用

## 目录结构

```text
.
├── docker-compose/
│   └── docker-compose.yml       # 运行 ZooKeeper 的 Docker Compose 配置
├── grpc/                        # gRPC 服务注册发现示例
│   ├── client/
│   │   └── client.go            # gRPC 客户端实现
│   ├── controller/
│   │   └── helloworld.go        # gRPC 服务控制器
│   ├── protobuf/                # Protocol Buffer 定义与生成代码
│   │   ├── helloworld.proto
│   │   ├── helloworld.pb.go
│   │   └── helloworld_grpc.pb.go
│   └── server/
│       ├── config.yaml          # gRPC 服务器配置
│       └── server.go            # gRPC 服务器实现
├── http/                        # HTTP 服务注册发现示例
│   ├── client/
│   │   └── client.go            # HTTP 客户端实现
│   └── server/
│       └── server.go            # HTTP 服务器实现
├── go.mod                       # Go 模块文件
└── go.sum                       # Go 模块校验和
```

## 核心配置项

`contrib/registry/zookeeper/v2` 提供的初始化函数与函数式配置项如下：

| 函数签名 | 说明 | 默认值 |
| --- | --- | --- |
| `zookeeper.New(address []string, opts ...Option) *Registry` | 连接 `ZooKeeper` 集群并创建 `*zookeeper.Registry` 实例（会话超时 `120s`，连接失败时会触发 `panic`） | 根路径 `/microservices` |
| `zookeeper.WithRootPath(path string) Option` | 自定义服务注册根路径（命名空间），用于隔离不同环境或业务域的服务节点 | `"/microservices"` |
| `zookeeper.WithDigestACL(user string, password string) Option` | 为注册创建的 `ZNode` 配置 `zk.DigestACL(zk.PermAll, user, password)` 权限 | `zk.WorldACL(zk.PermAll)` |

## 环境要求

- [Go](https://golang.org/dl/) `1.25` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6`
- [GoFrame ZooKeeper Registry](https://github.com/gogf/gf/tree/master/contrib/registry/zookeeper) `v2.10.6`
- `Docker`（用于启动本地 `ZooKeeper` 实例）或已部署的 `Apache ZooKeeper 3.x` 集群

## 使用说明

### 1. 启动 `ZooKeeper` 服务

```bash
cd docker-compose
docker compose up -d
```

或直接使用 `docker run` 启动：

```bash
docker run -d --name gf-zookeeper -p 2181:2181 zookeeper:3.9
```

### 2. 运行 `HTTP` 服务示例

```bash
# 终端 1：启动 HTTP 服务端（可开启多个终端启动多实例验证负载均衡）
cd http/server
go run server.go

# 终端 2：运行 HTTP 客户端发起服务发现请求
cd http/client
go run client.go
```

### 3. 运行 `gRPC` 服务示例

```bash
# 终端 1：启动 gRPC 服务端
cd grpc/server
go run server.go

# 终端 2：运行 gRPC 客户端发起 RPC 调用
cd grpc/client
go run client.go
```

### 4. 通过环境变量自定义命名空间与 ACL

示例支持通过环境变量灵活覆盖连接参数与配置项：

| 环境变量 | 说明 | 默认值 |
| --- | --- | --- |
| `ZK_ADDR` | `ZooKeeper` 服务地址 | `127.0.0.1:2181` |
| `ZK_ROOT_PATH` | 传给 `zookeeper.WithRootPath` 的自定义根路径 | `/gogf` |
| `ZK_USER` | 传给 `zookeeper.WithDigestACL` 的用户名（与 `ZK_PASSWORD` 同时非空时生效） | 空（使用 `WorldACL`） |
| `ZK_PASSWORD` | 传给 `zookeeper.WithDigestACL` 的密码 | 空（使用 `WorldACL`） |

例如，指定自定义命名空间路径与 Digest ACL 启动服务端：

```bash
ZK_ADDR=127.0.0.1:2181 ZK_ROOT_PATH=/demo-env ZK_USER=admin ZK_PASSWORD=secret go run server.go
```

## 实现说明

### 1. 注册中心初始化（`WithRootPath` 与 `WithDigestACL`）

```go
func newRegistry() *zookeeper.Registry {
	var (
		zkAddr   = genv.Get("ZK_ADDR", "127.0.0.1:2181").String()
		rootPath = genv.Get("ZK_ROOT_PATH", "/gogf").String()
		zkUser   = genv.Get("ZK_USER").String()
		zkPass   = genv.Get("ZK_PASSWORD").String()
		opts     = []zookeeper.Option{
			zookeeper.WithRootPath(rootPath),
		}
	)
	if zkUser != "" && zkPass != "" {
		opts = append(opts, zookeeper.WithDigestACL(zkUser, zkPass))
	}
	return zookeeper.New([]string{zkAddr}, opts...)
}
```

### 2. `HTTP` 服务注册与发现

- 服务端通过 `gsvc.SetRegistry(newRegistry())` 注册全局服务注册中心，创建命名为 `hello.svc` 的 `g.Server` 并启动，框架会自动将服务实例注册到 `ZooKeeper`
- 客户端同样配置 `ZooKeeper` 注册中心，结合 `gsel.SetBuilder(gsel.NewBuilderRoundRobin())` 与 `client.SetDiscovery(gsvc.GetRegistry())`，直接请求 `http://hello.svc/` 即可完成服务发现与轮询负载均衡

### 3. `gRPC` 服务注册与发现

- 服务端与客户端均通过 `grpcx.Resolver.Register(newRegistry())` 将 `ZooKeeper` 注册为 `grpcx` 的服务解析器
- 服务端在 `grpc/server/config.yaml` 中配置 `grpc.name: "demo"`，启动后自动向 `ZooKeeper` 注册实例；客户端通过 `grpcx.Client.MustNewGrpcClientConn("demo")` 自动发现并连接服务

### 4. 节点存储与保活机制

- **临时节点与多实例共存**：`Register` 会先创建持久的根路径与服务前缀节点，再以实例端点（`Endpoints`）作为子节点名创建临时节点（`zk.FlagEphemeral`），同一服务的多实例不会相互覆盖，在 `Search` 和 `Watch` 时会自动合并为同一服务的端点列表
- **会话恢复与自动重注册**：注册成功后组件会在后台定时检查 `ZooKeeper` 会话 ID（`SessionID`），当网络闪断导致会话重建时自动重新注册临时节点
- **并发查询去重与变更监听**：`Search` 与 `Watch` 内部基于 `singleflight.Group` 对同前缀查询做并发合并，并通过 `ChildrenW` 监听子节点变化以实时更新服务实例列表

## 注意事项

1. 请确保 `ZooKeeper` 服务已正常启动并监听在 `127.0.0.1:2181`（或 `ZK_ADDR` 指定的地址）
2. 服务端与客户端必须使用相同的 `WithRootPath` 命名空间路径，否则客户端无法发现目标服务
3. `zookeeper.New` 会在连接 `ZooKeeper` 失败时直接 `panic`，生产环境建议在服务启动前确保集群网络可达并传入多个集群节点地址（如 `[]string{"zk1:2181", "zk2:2181", "zk3:2181"}`）
4. `WithDigestACL(user, password)` 会在创建节点时为新节点写入 `zk.DigestACL(zk.PermAll, user, password)` 权限；若目标根路径节点已提前以其他 ACL 创建，请先确认节点权限策略一致
