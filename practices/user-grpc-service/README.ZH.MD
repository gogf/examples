---
title: gRPC项目示例
slug: /examples/practices/user-grpc-service
keywords: [gRPC, grpcx, 用户服务, CRUD, MySQL, DAO, GoFrame, 微服务, Protocol Buffers, protobuf, pbentity, gRPC反射, grpcurl, 参数校验, 业务逻辑, 数据访问, 模型, 实体, 代码生成, 工程实践]
description: '演示基于 GoFrame v2.10.6 与 grpcx 组件构建的完整用户管理 gRPC 微服务工程实践，全面涵盖 Protocol Buffers 接口协议定义、按依赖顺序执行 pbentity 与 pb 代码生成、MySQL 数据库集成与 DAO/DO/Entity 数据访问层、Service 层业务逻辑封装、UnaryValidate 一元拦截器参数校验以及 gRPC Server Reflection 反射服务注册，便于开发者使用 grpcurl 工具高效联调并掌握微服务架构落地方法。'
hide_title: true
---

# 用户 gRPC 服务实践

## 介绍

本示例展示了一个完整的基于 `gRPC` 和 `GoFrame` 框架构建的用户微服务，涵盖：

- 用户的完整 `CRUD` 操作（创建、查询、列表、删除）
- 基于 `Protocol Buffers` 和 `grpcx` 的 `gRPC` 服务实现
- 注册 `gRPC` 服务端反射（`reflection.Register(s.Server)`），支持 `grpcurl` 无 `.proto` 文件直接调试
- `MySQL` 数据库集成与 `DAO` 模式数据访问
- `Service` 层业务逻辑封装
- 从数据库 `Schema` 自动生成 `DAO` 与 `pbentity` 代码
- 生产级项目结构组织

## 目录结构

```text
.
├── api/                   # API 定义（由 "gf gen pb" 根据 "manifest/protobuf" 自动生成）
│   ├── pbentity/          # 自动生成的 protobuf 实体 Go 文件
│   └── user/              # 自动生成的用户服务 API Go 文件
│       └── v1/            # 自动生成的 API v1 版本 Go 文件
├── hack/                  # 开发工具
│   └── config.yaml        # CLI 工具配置
├── internal/              # 内部包
│   ├── cmd/               # 命令定义与 gRPC 服务器启动配置
│   ├── consts/            # 全局常量
│   ├── controller/        # 实现 API 接口的 gRPC 控制器
│   │   └── user/          # 用户控制器（自动生成 + 业务实现）
│   ├── dao/               # 数据访问对象（自动生成）
│   ├── model/             # 数据模型
│   │   ├── do/            # 数据对象（自动生成）
│   │   └── entity/        # 数据库实体（自动生成）
│   └── service/           # 业务逻辑
│       └── user/          # 用户服务包
├── manifest/              # 部署清单
│   ├── config/            # 配置文件
│   │   └── config.yaml    # 应用配置
│   ├── deploy/            # Kubernetes 等部署文件
│   ├── docker/            # Docker 文件
│   ├── protobuf/          # Protocol Buffer 定义
│   │   ├── pbentity/      # 实体定义（由 "gf gen pbentity" 从数据库自动生成）
│   │   └── user/          # 用户服务 protobuf 定义文件
│   └── sql/               # SQL 脚本
│       └── create.sql     # 数据库表结构
├── main.go                # 应用入口
├── go.mod                 # Go 模块文件
└── Makefile               # 构建自动化
```

## 功能特性

本示例展示了以下功能特性：

### 服务实现

- 基于 `Protocol Buffers` 和 `grpcx` 的 `gRPC` 服务器
- 用户 `CRUD` 操作（`Create`、`GetOne`、`GetList`、`Delete`）
- 通过 `grpcx.Server.UnaryValidate` 一元拦截器自动校验请求参数
- 注册 `gRPC Server Reflection`，支持 `grpcurl` 动态发现与调试接口
- 统一错误处理与上下文管理

### 数据库集成

- `MySQL` 数据库连接
- `DAO` 模式数据访问
- 自动生成 `DAO`、`DO`、`Entity` 和 `PBEntity` 代码
- 事务支持与链式查询构建器

### 项目组织

- 标准 `GoFrame` 项目结构
- 关注点分离（`Controller`、`Service`、`DAO`）
- 配置管理与日志支持
- `Makefile` 构建自动化

## 环境要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本
- [MySQL](https://www.mysql.com/) `5.7` 或更高版本
- [Protocol Buffers 编译器](https://grpc.io/docs/protobuf/)（`protoc`）

## 前置准备

### 安装 GoFrame CLI 工具

```bash
go install github.com/gogf/gf/cmd/gf/v2@latest
```

或者使用 `Makefile`：

```bash
make cli
```

### 配置 MySQL 数据库

使用 `Docker` 运行 `MySQL` 数据库：

```bash
docker run -d \
  --name mysql-user-service \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=12345678 \
  -e MYSQL_DATABASE=test \
  mysql:8.0
```

### 初始化数据库

执行 `SQL` 脚本创建用户表：

```bash
# 连接到 MySQL 并导入建表脚本
docker exec -i mysql-user-service mysql -uroot -p12345678 test < manifest/sql/create.sql
```

或者手动执行以下 `SQL`：

```sql
CREATE TABLE `user` (
    `id` int unsigned NOT NULL AUTO_INCREMENT COMMENT 'User ID',
    `passport` varchar(45) NOT NULL COMMENT 'User Passport',
    `password` varchar(45) NOT NULL COMMENT 'User Password',
    `nickname` varchar(45) NOT NULL COMMENT 'User Nickname',
    `create_at` datetime DEFAULT NULL COMMENT 'Created Time',
    `update_at` datetime DEFAULT NULL COMMENT 'Updated Time',
    `delete_at` datetime DEFAULT NULL COMMENT 'Deleted Time',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uniq_passport` (`passport`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 配置说明

在 `manifest/config/config.yaml` 中更新数据库配置：

```yaml
database:
  default:
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/test"
    debug: true
```

## 使用说明

### 生成代码

1. 从数据库生成 `DAO`、`DO` 和 `Entity` 代码：

   ```bash
   make dao
   ```

2. 从数据库生成 `Protocol Buffer` 实体文件到 `manifest/protobuf/pbentity`（须先于 `make pb` 执行，因为 `manifest/protobuf/user/v1/user.proto` 依赖 `import "pbentity/user.proto"`）：

   ```bash
   make pbentity
   ```

3. 编译 `manifest/protobuf` 下的 `.proto` 文件，生成 `api/pbentity`、`api/user` 的 `Go` 代码：

   ```bash
   make pb
   ```

### 运行服务器

安装依赖并启动 `gRPC` 服务器：

```bash
go mod tidy
go run main.go
```

服务器将在端口 `8000` 上启动，并自动注册 `gRPC` 反射服务（`reflection.Register(s.Server)`）。

### 测试服务

可以使用 `gRPC` 客户端测试服务。由于服务端已启用 `gRPC` 反射，以下是使用 `grpcurl` 直接调试的示例：

1. 安装 `grpcurl`：

   ```bash
   brew install grpcurl
   ```

2. 列出可用的服务：

   ```bash
   grpcurl -plaintext localhost:8000 list
   ```

3. 创建用户：

   ```bash
   grpcurl -plaintext -d '{"Passport":"user001","Password":"123456","Nickname":"测试用户"}' \
     localhost:8000 user.User/Create
   ```

4. 根据 `ID` 查询用户：

   ```bash
   grpcurl -plaintext -d '{"Id":1}' \
     localhost:8000 user.User/GetOne
   ```

5. 获取用户列表：

   ```bash
   grpcurl -plaintext -d '{"Page":1,"Size":10}' \
     localhost:8000 user.User/GetList
   ```

6. 删除用户：

   ```bash
   grpcurl -plaintext -d '{"Id":1}' \
     localhost:8000 user.User/Delete
   ```

## 接口文档

### 用户服务

#### Create

创建新用户。

**请求：**

```protobuf
message CreateReq {
    string Passport = 1; // 必填
    string Password = 2; // 必填
    string Nickname = 3; // 必填
}
```

**响应：**

```protobuf
message CreateRes {}
```

#### GetOne

根据 `ID` 获取用户详情。

**请求：**

```protobuf
message GetOneReq {
    uint64 Id = 1; // 必填
}
```

**响应：**

```protobuf
message GetOneRes {
    pbentity.User User = 1;
}
```

#### GetList

获取分页用户列表。

**请求：**

```protobuf
message GetListReq {
    int32 Page = 1;
    int32 Size = 2;
}
```

**响应：**

```protobuf
message GetListRes {
    repeated pbentity.User Users = 1;
}
```

#### Delete

根据 `ID` 删除用户。

**请求：**

```protobuf
message DeleteReq {
    uint64 Id = 1; // 必填，最小值：1
}
```

**响应：**

```protobuf
message DeleteRes {}
```

## 实现细节

### 服务启动与反射注册

`internal/cmd/cmd.go` 初始化 `grpcx.Server`，启用参数校验拦截器 `grpcx.Server.UnaryValidate`，并注册用户控制器与 `gRPC` 反射服务：

```go
c := grpcx.Server.NewConfig()
c.Options = append(c.Options, []grpc.ServerOption{
    grpcx.Server.ChainUnary(
        grpcx.Server.UnaryValidate,
    )}...,
)
s := grpcx.Server.New(c)
user.Register(s)
reflection.Register(s.Server)
s.Run()
```

### Controller 层

`internal/controller/user/user.go` 实现了 `gRPC` 服务接口：

- 处理传入的 `gRPC` 请求
- 结合 `UnaryValidate` 自动验证请求参数
- 调用 `Service` 层处理业务逻辑
- 返回格式化的响应

### Service 层

`internal/service/user/user.go` 直接实现业务逻辑（无需额外的 `internal/logic` 目录）：

- 根据 `ID` 查询用户
- 删除用户
- 可扩展更复杂的业务规则

### DAO 层

`internal/dao/user.go` 提供数据库访问：

- 从数据库 `Schema` 自动生成
- 提供类型安全的数据库操作
- 支持链式查询构建器

### 数据模型

- **DO (`Domain Object`)**：用于数据库写入与条件构建
- **Entity**：表示数据库表结构
- **PBEntity**：用于 `gRPC` 响应的 `Protocol Buffer` 实体

## 开发指南

### 生成所有代码

按依赖顺序依次执行以下命令：

```bash
# 1. 从数据库生成 DAO / DO / Entity 文件
make dao

# 2. 从数据库生成 Protocol Buffer Entity 文件到 manifest/protobuf/pbentity
make pbentity

# 3. 编译 manifest/protobuf 下的 .proto 文件，生成 api/pbentity 和 api/user 的 Go 代码
make pb
```

### 构建 Docker 镜像

```bash
make image
```

### 部署到 Kubernetes

```bash
make deploy
```

## 注意事项

- 启动应用前请确保 `MySQL` 已运行
- 默认数据库凭据为 `root:12345678`（生产环境请修改）
- 服务默认使用端口 `8000`
- `Protocol Buffer` 文件位于 `manifest/protobuf`，请始终先执行 `make pbentity` 再执行 `make pb`
- 本示例注册了 `reflection.Register(s.Server)` 以方便开发期使用 `grpcurl` 调试；在生产环境中请根据安全策略决定是否关闭反射服务
- `SQL Schema` 位于 `manifest/sql/create.sql`
