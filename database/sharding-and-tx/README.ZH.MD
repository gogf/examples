---
title: '数据库分片与高级事务示例'
slug: /examples/database/sharding-and-tx
keywords: [goframe, 数据库, ORM, gdb, 分库分表, Sharding, DefaultShardingRule, ShardingRule, shardingPattern, 分区查询, Partition, 事务传播, TransactionWithOptions, TxOptions, 隔离级别, 只读事务, 多数据库驱动, SQLite, MySQL]
description: '演示如何在 GoFrame v2.10.6 中使用数据库 ORM 高级特性，涵盖基于 Model.Sharding、ShardingConfig、DefaultShardingRule 与自定义 ShardingRule 的分库分表方案及 gf gen dao 的 shardingPattern 配置，基于 Model.Partition 的分区表查询与写操作保护机制，基于 TransactionWithOptions、BeginWithOptions 与 TxOptions 的 7 种事务传播行为、事务隔离级别与只读事务控制，以及基于 contrib/drivers 的多数据库驱动与多数据源分组接入实践。示例默认基于纯 Go 嵌入式 SQLite 驱动开箱即运行，并支持通过环境变量连接 MySQL 验证真实分区表查询。'
hide_title: true
sidebar_position: 2
---

# 数据库分片与高级事务示例

## 介绍

本示例完整演示了 `GoFrame`（基于 `v2.10.6`）数据库 `ORM` 组件（`gdb`）的核心进阶能力，涵盖以下四个生产级场景：

- **分库分表（`Model.Sharding`）**：使用内置的 `gdb.DefaultShardingRule` 实现多库多表取模/哈希分片，通过 `gdb.ModelHandler` 复用分片配置（与 `gf gen dao` 的 `shardingPattern` 生成模式一致），并实现自定义 `gdb.ShardingRule`（按月分表）。
- **分区表查询（`Model.Partition`）**：展示 `GoFrame v2.10.6` 中 `Model.Partition` 在支持分区语法的驱动（如 `MySQL`、`MariaDB`、`TiDB`、`OceanBase`）下生成 `PARTITION (...)` 子句及对写操作的防误改保护（返回 `gcode.CodeNotSupported`），以及在不支持驱动（如 `SQLite`）下的无副作用兼容行为。
- **高级事务控制（`TransactionWithOptions` / `BeginWithOptions` / `TxOptions`）**：完整演示全部 `7` 种事务传播行为（`Propagation`）、事务隔离级别（`Isolation`）与只读事务（`ReadOnly`），并通过独立的 `audit` 数据源演示 `PropagationRequiresNew` 独立提交审计日志。
- **多数据库驱动与多数据源接入（`contrib/drivers/*`）**：默认通过纯 `Go` 的 `contrib/drivers/sqlite/v2` 实现零外部依赖开箱运行，同时提供 `MySQL`、`PostgreSQL` 等多驱动与主从读写分离配置模板。

## 环境要求

- [Go](https://golang.org/dl/) `1.25` 或更高版本
- [GoFrame](https://goframe.org) `v2.10.6`
- 默认运行无需外部数据库（内置纯 `Go` `SQLite` 驱动）；如需运行实时 `MySQL` 分区表验证，可提供任意 `MySQL 8.0+` 实例

## 目录结构

```text
.
├── config.yaml         # 多数据源配置（default/audit SQLite 组 + MySQL/PostgreSQL 模板）
├── hack/
│   └── config.yaml     # gf gen dao shardingPattern 分表代码生成配置示例
├── go.mod              # Go 模块文件（gf/v2 v2.10.6 及 sqlite/mysql 驱动）
├── go.sum              # Go 模块校验和
├── main.go             # 程序入口，按顺序执行分片、分区与事务演示
├── sharding.go         # 分库分表（DefaultShardingRule + 自定义 MonthlyShardingRule）
├── partition.go        # Model.Partition 分区查询与写操作保护演示
└── transaction.go      # 7 种事务传播行为、隔离级别、只读事务与 BeginWithOptions
```

## 快速运行

1. 进入示例目录并拉取依赖：

   ```bash
   cd database/sharding-and-tx
   go mod tidy
   ```

2. 直接运行（使用内置 `SQLite` 驱动，零外部依赖）：

   ```bash
   go run .
   ```

3. （可选）传入 `MYSQL_LINK` 环境变量，同时执行真实 `MySQL` 分区表查询与写操作拒绝保护验证：

   ```bash
   MYSQL_LINK="mysql:root:12345678@tcp(127.0.0.1:3306)/test?loc=Local&parseTime=true" go run .
   ```

## 核心特性解析

### 1. 分库分表（`Model.Sharding` 与 `shardingPattern`）

`GoFrame` 通过 `Model.Sharding(gdb.ShardingConfig)` 与 `Model.ShardingValue(value)` 在运行时动态路由目标库（`Schema`）和目标表（`Table`）：

- **内置规则 `gdb.DefaultShardingRule`**：
  - 当 `ShardingValue` 为数值类型（整数或浮点）时直接按 `uint64(value) % Count` 取模路由；
  - 当 `ShardingValue` 为字符串等非数值类型时，使用 `FNV-1a`（`fnv.New64a()`）计算哈希值后取模路由。
- **自定义规则 `gdb.ShardingRule`**：只需实现 `SchemaName` 与 `TableName` 两个方法即可支持按时间（如 `MonthlyShardingRule` 生成 `event_log_202601`）、按租户或按一致性哈希分片。
- **结合 `gf gen dao` 的 `shardingPattern`**：在 `hack/config.yaml` 中配置 `shardingPattern` 后，执行 `gf gen dao` 会将匹配模式的分表（如 `orders_0`、`orders_1` 等）合并生成统一的 `dao.Orders`，并自动注入 `ordersShardingHandler` 模板代码：

```yaml
gfcli:
  gen:
    dao:
      - link: "mysql:root:12345678@tcp(127.0.0.1:3306)/shop"
        shardingPattern:
          - "orders_?"
          - "orders_item_?"
```

:::tip
当 `shardingPattern` 中存在前缀重叠的规则（如 `orders_?` 与 `orders_item_?`）时，`gf gen dao` 会自动按规则特异性（较长模式优先）排序匹配，不受配置文件书写顺序影响。
:::

### 2. 分区表查询（`Model.Partition`）

`Model.Partition(partitions ...string)` 允许在 `SELECT` 语句中显式限定要扫描的数据库分区，提升大表查询性能：

```go
var rows []AccessLogEntity
err := mysqlDB.Model("access_log").
    Ctx(ctx).
    Partition("p202601", "p202602").
    As("l").
    OrderAsc("l.id").
    Scan(&rows)
// 实际生成 SQL：
// SELECT * FROM `access_log` PARTITION (`p202601`,`p202602`) AS `l` ORDER BY `l`.`id` ASC
```

在 `GoFrame v2.10.6` 中使用 `Model.Partition` 需注意以下约束：

1. **驱动支持范围**：`contrib/drivers/mysql/v2` 实现了 `FormatPartitionClause`，嵌入 `*mysql.Driver` 的驱动（`MariaDB`、`TiDB`、`OceanBase`）自动继承该能力；未实现 `FormatPartitionClause` 的驱动（如 `SQLite`）会忽略 `Partition()` 指定的分区名而不生成非法 `SQL`。
2. **仅限 `SELECT` 查询，写操作受保护**：在支持分区子句的驱动上，对携带 `Partition()` 的模型调用 `Insert`、`Update` 或 `Delete` 时，`GoFrame` 会主动拒绝执行并返回 `gcode.CodeNotSupported` 错误，避免静默影响全表所有分区。
3. **传参格式**：传入裸分区名即可（例如 `"p202601"`，无需手动加反引号），驱动会自动进行标识符转义以防范 `SQL` 注入。

### 3. 事务传播、隔离级别与只读事务（`TxOptions`）

通过 `db.TransactionWithOptions(ctx, gdb.TxOptions{...}, fn)` 可精确控制嵌套事务传播策略、隔离级别与只读属性：

| `Propagation` 常量 | 行为说明 |
| --- | --- |
| `gdb.PropagationNested`（默认） | 当前存在事务时开启嵌套事务（`SAVEPOINT`），内层回滚不影响外层；无事务时开启新事务。当 `TxOptions.Propagation` 留空时默认使用此值。 |
| `gdb.PropagationRequired` | 当前存在事务时直接复用现有事务（不创建 `SAVEPOINT`）；无事务时开启新事务。 |
| `gdb.PropagationRequiresNew` | 挂起当前事务（从 `ctx` 中清除外层事务），始终开启一个全新独立事务。 |
| `gdb.PropagationSupports` | 当前存在事务时加入该事务；无事务时以非事务方式执行。 |
| `gdb.PropagationNotSupported` | 挂起当前事务，始终以非事务方式执行。 |
| `gdb.PropagationMandatory` | 必须在已有事务中执行；若当前无活跃事务，返回 `gcode.CodeInvalidOperation` 错误。 |
| `gdb.PropagationNever` | 必须在无事务状态下执行；若当前已处于事务中，返回 `gcode.CodeInvalidOperation` 错误。 |

此外，`TxOptions` 还支持：
- `Isolation`：指定标准库 `sql.IsolationLevel`（如 `sql.LevelReadCommitted`、`sql.LevelRepeatableRead`、`sql.LevelSerializable`），留空则沿用数据库默认级别；
- `ReadOnly`：标记为只读事务（`MySQL` / `PostgreSQL` 等数据库会在引擎层拒绝写语句）；
- `db.BeginWithOptions(ctx, opts)`：需要手动控制 `Commit()` / `Rollback()` 时使用。

### 4. 多数据库驱动与多数据源接入（`contrib/drivers/*`）

`GoFrame` 采用可插拔驱动架构，按需匿名导入对应的官方 `contrib/drivers` 子模块并在 `config.yaml` 中配置连接组即可：

| 数据库 | 驱动包导入路径 | `link` 前缀 |
| --- | --- | --- |
| `MySQL` | `github.com/gogf/gf/contrib/drivers/mysql/v2` | `mysql:` |
| `PostgreSQL` | `github.com/gogf/gf/contrib/drivers/pgsql/v2` | `pgsql:` |
| `SQLite`（纯 Go） | `github.com/gogf/gf/contrib/drivers/sqlite/v2` | `sqlite:` |
| `SQLite`（CGO） | `github.com/gogf/gf/contrib/drivers/sqlitecgo/v2` | `sqlite:` |
| `SQL Server` | `github.com/gogf/gf/contrib/drivers/mssql/v2` | `mssql:` |
| `Oracle` | `github.com/gogf/gf/contrib/drivers/oracle/v2` | `oracle:` |
| `ClickHouse` | `github.com/gogf/gf/contrib/drivers/clickhouse/v2` | `clickhouse:` |
| `MariaDB` | `github.com/gogf/gf/contrib/drivers/mariadb/v2` | `mariadb:` |
| `TiDB` | `github.com/gogf/gf/contrib/drivers/tidb/v2` | `tidb:` |
| `OceanBase` | `github.com/gogf/gf/contrib/drivers/oceanbase/v2` | `oceanbase:` |
| `达梦（DM）` | `github.com/gogf/gf/contrib/drivers/dm/v2` | `dm:` |
| `GaussDB` | `github.com/gogf/gf/contrib/drivers/gaussdb/v2` | `gaussdb:` |

## 注意事项

- 在使用 `DO` 结构体执行 `Insert` / `Update` 时，请嵌入 `g.Meta` 并声明 `orm:"table:..., do:true"` 标签（`gf gen dao` 会自动生成），使 `ORM` 自动忽略未赋值的 `nil` 字段，避免将其他列误更新为 `NULL`。
- `SQLite` 单文件在同一时刻仅允许一个写事务：在 `SQLite` 上对同一库文件嵌套执行 `PropagationRequiresNew` 写操作会触发 `database is locked`，本示例通过只读快照验证同库 `REQUIRES_NEW` 隔离性，并通过独立 `audit` 数据源演示独立提交审计日志；在 `MySQL` / `PostgreSQL` 上可直接对同一数据库执行 `REQUIRES_NEW` 并发写入。
- 示例在 `ShardingSchemaConfig` 下暂不支持跨不同 `database` 配置节点（不同物理实例）的自动路由，多实例分片建议结合多个命名数据源分组实现。
