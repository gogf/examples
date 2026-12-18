---
title: 'ZooKeeper'
slug: '/examples/registry/zookeeper'
keywords: ['GoFrame', 'GoFrame framework', 'service registry', 'ZooKeeper', 'service discovery', 'service registration', 'gsvc', 'contrib/registry/zookeeper', 'WithRootPath', 'WithDigestACL', 'ephemeral znode', 'HTTP service discovery', 'gRPC service discovery', 'grpcx', 'load balancing', 'microservices']
description: 'Demonstrates integrating Apache ZooKeeper as a service registry in GoFrame v2.10.6 for distributed service registration and discovery. Covers complete HTTP (ghttp/gclient) and gRPC (grpcx) server and client examples, zookeeper.New initialization, custom root path namespace via WithRootPath, digest ACL permissions via WithDigestACL, ephemeral ZNode session keepalive with automatic re-registration, multi-instance endpoint merging, and real-time Watch discovery.'
hide_title: true
sidebar_position: 1
---

# Registry - `ZooKeeper` Integration

## Description

This example demonstrates how to integrate `Apache ZooKeeper` as a service registry in `GoFrame` applications using `github.com/gogf/gf/contrib/registry/zookeeper/v2`. It showcases:

- Initializing a `ZooKeeper` registry with `zookeeper.New` implementing `gsvc.Registry`
- Customizing the registry namespace root path with `zookeeper.WithRootPath`
- Configuring Digest ACL permissions on created ZNodes with `zookeeper.WithDigestACL`
- Automatic registration and round-robin service discovery for `HTTP` services (`ghttp` / `gclient` + `gsel`)
- Automatic registration, service discovery, and `RPC` calls for `gRPC` services (`grpcx`)

## Directory Structure

```text
.
├── docker-compose/
│   └── docker-compose.yml       # Docker Compose configuration for ZooKeeper
├── grpc/                        # gRPC service registry and discovery example
│   ├── client/
│   │   └── client.go            # gRPC client implementation
│   ├── controller/
│   │   └── helloworld.go        # gRPC service controller
│   ├── protobuf/                # Protocol Buffer definitions and generated code
│   │   ├── helloworld.proto
│   │   ├── helloworld.pb.go
│   │   └── helloworld_grpc.pb.go
│   └── server/
│       ├── config.yaml          # gRPC server configuration
│       └── server.go            # gRPC server implementation
├── http/                        # HTTP service registry and discovery example
│   ├── client/
│   │   └── client.go            # HTTP client implementation
│   └── server/
│       └── server.go            # HTTP server implementation
├── go.mod                       # Go module file
└── go.sum                       # Go module checksums
```

## Core Options

The initialization function and functional options provided by `contrib/registry/zookeeper/v2`:

| Function Signature | Description | Default |
| --- | --- | --- |
| `zookeeper.New(address []string, opts ...Option) *Registry` | Connects to the `ZooKeeper` ensemble and creates a `*zookeeper.Registry` (120s session timeout; panics on connection error) | Root path `/microservices` |
| `zookeeper.WithRootPath(path string) Option` | Sets a custom root path (namespace) for registered service nodes to isolate environments or domains | `"/microservices"` |
| `zookeeper.WithDigestACL(user string, password string) Option` | Sets `zk.DigestACL(zk.PermAll, user, password)` on newly created ZNodes | `zk.WorldACL(zk.PermAll)` |

## Requirements

- [Go](https://golang.org/dl/) `1.25` or higher
- [GoFrame](https://goframe.org) `v2.10.6`
- [GoFrame ZooKeeper Registry](https://github.com/gogf/gf/tree/master/contrib/registry/zookeeper) `v2.10.6`
- `Docker` (for running a local `ZooKeeper` instance) or an existing `Apache ZooKeeper 3.x` cluster

## Usage

### 1. Start `ZooKeeper`

```bash
cd docker-compose
docker compose up -d
```

Or start directly with `docker run`:

```bash
docker run -d --name gf-zookeeper -p 2181:2181 zookeeper:3.9
```

### 2. Run the `HTTP` Example

```bash
# Terminal 1: Start the HTTP server (you can run multiple instances to test load balancing)
cd http/server
go run server.go

# Terminal 2: Run the HTTP client to discover and invoke the service
cd http/client
go run client.go
```

### 3. Run the `gRPC` Example

```bash
# Terminal 1: Start the gRPC server
cd grpc/server
go run server.go

# Terminal 2: Run the gRPC client to invoke SayHello
cd grpc/client
go run client.go
```

### 4. Customize Namespace and ACL via Environment Variables

The example supports overriding connection settings and options via environment variables:

| Environment Variable | Description | Default |
| --- | --- | --- |
| `ZK_ADDR` | `ZooKeeper` server address | `127.0.0.1:2181` |
| `ZK_ROOT_PATH` | Custom root path passed to `zookeeper.WithRootPath` | `/gogf` |
| `ZK_USER` | Username passed to `zookeeper.WithDigestACL` (enabled when both `ZK_USER` and `ZK_PASSWORD` are non-empty) | Empty (uses `WorldACL`) |
| `ZK_PASSWORD` | Password passed to `zookeeper.WithDigestACL` | Empty (uses `WorldACL`) |

For example, start the server with a custom namespace and Digest ACL:

```bash
ZK_ADDR=127.0.0.1:2181 ZK_ROOT_PATH=/demo-env ZK_USER=admin ZK_PASSWORD=secret go run server.go
```

## Implementation Details

### 1. Registry Initialization (`WithRootPath` and `WithDigestACL`)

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

### 2. `HTTP` Service Registration and Discovery

- The server registers the global registry via `gsvc.SetRegistry(newRegistry())` and starts `g.Server("hello.svc")`, automatically registering its endpoints in `ZooKeeper`
- The client configures the same `ZooKeeper` registry, sets round-robin load balancing with `gsel.SetBuilder(gsel.NewBuilderRoundRobin())` and `client.SetDiscovery(gsvc.GetRegistry())`, and sends requests directly to `http://hello.svc/`

### 3. `gRPC` Service Registration and Discovery

- Both server and client register `ZooKeeper` with `grpcx.Resolver.Register(newRegistry())`
- The server declares `grpc.name: "demo"` in `grpc/server/config.yaml` and automatically registers on startup; the client connects via `grpcx.Client.MustNewGrpcClientConn("demo")`

### 4. ZNode Storage and Keepalive Mechanism

- **Ephemeral ZNodes and Multi-Instance Coexistence**: `Register` creates persistent namespace and service prefix nodes, then creates an ephemeral child node (`zk.FlagEphemeral`) named after the instance endpoints so multiple instances of the same service do not overwrite one another. `Search` and `Watch` automatically merge instances with the same prefix into a single service with all endpoints
- **Session Recovery and Re-Registration**: After registration, a background goroutine monitors `SessionID` every second and automatically re-creates the ephemeral ZNode if the `ZooKeeper` session changes after a reconnect
- **Deduplicated Queries and Watching**: `Search` and `Watch` use `singleflight.Group` to deduplicate concurrent lookups per prefix and subscribe to child node changes via `ChildrenW`

## Notes

1. Ensure `ZooKeeper` is running and accessible at `127.0.0.1:2181` (or the address specified by `ZK_ADDR`)
2. Both server and client must use the same `WithRootPath` namespace so the client can discover registered instances
3. `zookeeper.New` panics if the initial connection fails; in production, ensure network reachability and pass multiple ensemble addresses (e.g., `[]string{"zk1:2181", "zk2:2181", "zk3:2181"}`)
4. `WithDigestACL(user, password)` applies `zk.DigestACL(zk.PermAll, user, password)` when creating new ZNodes; if the root path ZNode already exists with a different ACL, make sure your cluster ACL configuration matches
