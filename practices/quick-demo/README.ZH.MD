---
title: '快速开发示例'
slug: '/examples/practices/quick-demo'
description: '基于 GoFrame v2.10.6 的快速入门 HTTP RESTful API 工程实践示例，全面展示标准项目目录结构、规范路由与 g.Meta 标签接口定义、用户增删改查完整业务接口、MySQL 数据库集成与 DAO/DO/Entity 代码自动生成、请求参数规则验证、统一响应处理中间件以及 OpenAPI 与 Swagger 接口文档自动生成，帮助开发者快速掌握 GoFrame 分层开发模式并高效搭建生产级 Web 服务。'
keywords: [GoFrame, 快速开始, HTTP服务器, RESTful API, MySQL, CRUD操作, OpenAPI, Swagger, DAO模式, ORM, Web开发, Go框架, API开发, 数据库集成, 代码自动生成, 项目模板, 标准结构, 配置管理, 中间件, 响应处理]
hide_title: true
---

# 快速开发示例

## 简介

`quick-demo` 是一个快速入门 `HTTP` 服务示例，展示如何使用 `GoFrame` 框架进行规范化快速开发。它提供了完整的用户 `RESTful API` 实现，包含用户 `CRUD` 操作、`MySQL` 数据库集成以及 `OpenAPI` / `Swagger` 文档自动生成。该示例遵循 `GoFrame` 的标准项目结构和工程最佳实践，是学习 `GoFrame` 或初始化新项目的理想起点。

## 项目结构

```text
quick-demo/
├── api/                  # API接口定义
│   └── user/             # 用户模块API
│       ├── user.go       # 用于API完整性检测的接口（由 gf gen ctrl 自动生成）
│       └── v1/
│           └── user.go   # 用户CRUD API定义（v1版本）
├── hack/                 # 开发工具配置
│   └── config.yaml       # CLI工具配置
├── internal/             # 内部实现
│   ├── cmd/              # 命令层
│   │   └── cmd.go        # 服务器初始化与路由注册
│   ├── consts/           # 常量定义
│   ├── controller/       # 控制器层（自动生成 + 接口实现）
│   │   └── user/         # 用户CRUD控制器
│   ├── dao/              # 数据访问对象（自动生成）
│   ├── model/            # 数据模型
│   │   ├── do/           # 数据对象（自动生成）
│   │   └── entity/       # 数据库实体（自动生成）
│   └── service/          # 业务逻辑层
├── manifest/             # 应用交付清单
│   ├── config/           # 配置文件
│   │   └── config.yaml   # 主配置文件
│   ├── deploy/           # 部署配置
│   └── docker/           # Docker配置
├── main.go               # 应用程序入口
├── Makefile              # 构建自动化脚本
└── go.mod                # Go模块定义
```

## 特性

- **`RESTful API` 设计**：遵循 `RESTful` 规范的完整用户 `CRUD` 操作（创建、更新、删除、单条查询、条件列表查询）
- **`MySQL` 集成**：使用 `GoFrame` 的 `DAO` 模式和 `ORM` 进行类型安全的数据库操作
- **`OpenAPI` / `Swagger`**：基于 `g.Meta` 与结构体标签自动生成 `API` 文档和 `Swagger UI`
- **标准项目结构**：遵循 `GoFrame` 推荐的工程分层结构，具备良好的可扩展性
- **代码自动生成**：从数据库表结构自动生成 `DAO`、`DO` 和 `Entity` 代码，并支持通过 `gf gen ctrl` 自动生成接口完整性校验和控制器骨架
- **请求参数验证**：通过结构体 `v` 标签内置请求参数验证规则
- **配置管理**：基于 `YAML` 的集中配置管理，支持环境变量覆盖
- **统一响应中间件**：通过 `ghttp.MiddlewareHandlerResponse` 统一封装 `code`、`message` 和 `data` 响应结构

## 要求

- [Go](https://golang.org/dl/) `1.25.0` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6` 或更高版本
- [MySQL](https://www.mysql.com/) `8.0` 或更高版本

## 前置条件

**使用 `Docker` 启动 `MySQL`：**

```bash
docker run -d \
  --name mysql \
  -p 3306:3306 \
  -e MYSQL_ROOT_PASSWORD=12345678 \
  -e MYSQL_DATABASE=test \
  mysql:8.0
```

**创建用户表：**

```sql
CREATE TABLE `user` (
  `id` int unsigned NOT NULL AUTO_INCREMENT COMMENT 'user id',
  `name` varchar(50) NOT NULL COMMENT 'user name',
  `status` int NOT NULL DEFAULT '0' COMMENT 'user status',
  `age` int unsigned NOT NULL COMMENT 'user age',
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

## 安装

```bash
cd /path/to/examples/practices/quick-demo
go mod tidy
```

## 使用

**启动服务：**

```bash
go run main.go
```

服务将在 `http://localhost:8000` 启动。

**访问 `API` 文档：**

- `Swagger UI`：`http://localhost:8000/swagger`
- `OpenAPI` 规范：`http://localhost:8000/api.json`

## API参考

### 用户接口

**创建用户**

`POST /user`

```bash
curl -X POST http://localhost:8000/user \
  -H "Content-Type: application/json" \
  -d '{
    "name": "john",
    "age": 25
  }'
```

响应：

```json
{
  "code": 0,
  "message": "",
  "data": {
    "id": 1
  }
}
```

**更新用户**

`PUT /user/{id}`

```bash
curl -X PUT http://localhost:8000/user/1 \
  -H "Content-Type: application/json" \
  -d '{
    "name": "john_updated",
    "age": 26,
    "status": 0
  }'
```

**删除用户**

`DELETE /user/{id}`

```bash
curl -X DELETE http://localhost:8000/user/1
```

**获取单个用户**

`GET /user/{id}`

```bash
curl http://localhost:8000/user/1
```

响应：

```json
{
  "code": 0,
  "message": "",
  "data": {
    "id": 1,
    "name": "john",
    "status": 0,
    "age": 25
  }
}
```

**获取用户列表**

`GET /user`

```bash
# 获取所有用户
curl http://localhost:8000/user

# 按年龄过滤
curl "http://localhost:8000/user?age=25"

# 按状态过滤
curl "http://localhost:8000/user?status=0"
```

响应：

```json
{
  "code": 0,
  "message": "",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "john",
        "status": 0,
        "age": 25
      }
    ]
  }
}
```

## 实现细节

### API定义

`API` 接口使用 `GoFrame` 的 `g.Meta` 标签定义，实现自动路由绑定、参数校验与 `OpenAPI` 文档生成：

```go
type CreateReq struct {
    g.Meta `path:"/user" method:"post" tags:"User" summary:"Create user"`
    Name   string `v:"required|length:3,10" dc:"user name"`
    Age    uint   `v:"required|between:18,200" dc:"user age"`
}
```

### 控制器实现

控制器实现每个 `API` 端点的处理逻辑：

```go
func (c *ControllerV1) Create(ctx context.Context, req *v1.CreateReq) (res *v1.CreateRes, err error) {
    insertId, err := dao.User.Ctx(ctx).Data(do.User{
        Name:   req.Name,
        Status: v1.StatusOK,
        Age:    req.Age,
    }).InsertAndGetId()
    if err != nil {
        return nil, err
    }
    res = &v1.CreateRes{Id: insertId}
    return
}
```

### 路由注册与响应中间件

在 `internal/cmd/cmd.go` 中通过分组路由绑定 `user.NewV1()` 控制器，并启用 `ghttp.MiddlewareHandlerResponse` 统一响应处理中间件，确保所有接口返回一致的 `code`、`message` 和 `data` 字段格式：

```go
s := g.Server()
s.Group("/", func(group *ghttp.RouterGroup) {
    group.Middleware(ghttp.MiddlewareHandlerResponse)
    group.Bind(
        user.NewV1(),
    )
})
s.Run()
```

### DAO模式

项目使用 `GoFrame` 的 `DAO` 模式进行数据库操作，代码可通过 `make dao`（`gf gen dao`）自动生成：

- `internal/dao/`：数据访问层（自动生成）
- `internal/model/do/`：数据库操作的数据对象（自动生成）
- `internal/model/entity/`：数据库表结构实体（自动生成）

## 配置

配置通过 `manifest/config/config.yaml` 管理：

```yaml
server:
  address: ":8000"
  openapiPath: "/api.json"
  swaggerPath: "/swagger"

logger:
  level: "all"
  stdout: true

database:
  default:
    link: "mysql:root:12345678@tcp(127.0.0.1:3306)/test"
```
