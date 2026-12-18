---
title: 'Database Sharding & Advanced Transactions'
slug: /examples/database/sharding-and-tx
keywords: [goframe, database, ORM, gdb, sharding, Model.Sharding, DefaultShardingRule, ShardingRule, shardingPattern, partition, Model.Partition, transaction propagation, TransactionWithOptions, TxOptions, isolation level, read-only transaction, multi-driver, SQLite, MySQL]
description: 'Demonstrates advanced GoFrame v2.10.6 database ORM capabilities including database and table sharding with Model.Sharding, ShardingConfig, DefaultShardingRule, custom ShardingRule, and gf gen dao shardingPattern; partitioned table SELECT queries and write-guard protection via Model.Partition; all seven transaction propagation behaviors, isolation levels, and read-only mode via TransactionWithOptions, BeginWithOptions, and TxOptions; and multi-driver, multi-group database integration with contrib/drivers. Runs out of the box with pure-Go embedded SQLite and optionally validates live MySQL partitioned tables.'
hide_title: true
sidebar_position: 2
---

# Database Sharding & Advanced Transactions

## Description

This example provides a complete, runnable demonstration of advanced database ORM (`gdb`) capabilities in `GoFrame` (`v2.10.6`), covering four production scenarios:

- **Database & Table Sharding (`Model.Sharding`)**: Demonstrates combined schema and table sharding with `gdb.DefaultShardingRule`, reusable `gdb.ModelHandler` setup matching `gf gen dao --shardingPattern`, and a custom `gdb.ShardingRule` for monthly table sharding.
- **Partitioned Table Queries (`Model.Partition`)**: Demonstrates how `Model.Partition` emits `PARTITION (...)` clauses for supported drivers (`MySQL`, `MariaDB`, `TiDB`, `OceanBase`), protects write operations (`Insert`/`Update`/`Delete`) by returning `gcode.CodeNotSupported`, and remains inert on drivers without partition selection syntax (such as `SQLite`).
- **Advanced Transaction Control (`TransactionWithOptions` / `BeginWithOptions` / `TxOptions`)**: Demonstrates all `7` transaction propagation behaviors (`Propagation`), transaction isolation levels (`Isolation`), read-only transactions (`ReadOnly`), and independent audit logging with `PropagationRequiresNew`.
- **Multi-Driver & Multi-Group Setup (`contrib/drivers/*`)**: Runs out of the box using pure-Go `contrib/drivers/sqlite/v2` with zero external dependencies, alongside ready-to-use `MySQL` and `PostgreSQL` configuration templates.

## Requirements

- [Go](https://golang.org/dl/) `1.25` or higher
- [GoFrame](https://goframe.org) `v2.10.6`
- No external database is required for default execution (uses pure-Go embedded `SQLite`). Optionally, any `MySQL 8.0+` instance can be supplied via `MYSQL_LINK` to verify live partition queries.

## Structure

```text
.
├── config.yaml         # Multi-datasource config (default/audit SQLite groups + MySQL/PostgreSQL templates)
├── hack/
│   └── config.yaml     # gf gen dao shardingPattern code generation configuration
├── go.mod              # Go module file (gf/v2 v2.10.6 + sqlite & mysql drivers)
├── go.sum              # Go module checksums
├── main.go             # Entry point executing sharding, partition, and transaction demos
├── sharding.go         # Schema/table sharding (DefaultShardingRule + custom MonthlyShardingRule)
├── partition.go        # Model.Partition SELECT query & write-guard protection demo
└── transaction.go      # All 7 propagation modes, isolation levels, ReadOnly, and BeginWithOptions
```

## Usage

1. Navigate to the example directory and install dependencies:

   ```bash
   cd database/sharding-and-tx
   go mod tidy
   ```

2. Run the example directly (zero external database required):

   ```bash
   go run .
   ```

3. (Optional) Supply `MYSQL_LINK` to also execute live `MySQL` partitioned table queries and write-guard verification:

   ```bash
   MYSQL_LINK="mysql:root:12345678@tcp(127.0.0.1:3306)/test?loc=Local&parseTime=true" go run .
   ```

## Implementation Details

### 1. Database & Table Sharding (`Model.Sharding` & `shardingPattern`)

`GoFrame` dynamically routes queries and mutations to the target schema and physical table via `Model.Sharding(gdb.ShardingConfig)` and `Model.ShardingValue(value)`:

- **Built-in `gdb.DefaultShardingRule`**:
  - Numeric sharding values (integers/floats) are routed via `uint64(value) % Count`;
  - String and other non-numeric values are hashed with `FNV-1a` (`fnv.New64a()`) before applying modulo.
- **Custom `gdb.ShardingRule`**: Implement `SchemaName` and `TableName` to support time-based sharding (such as `MonthlyShardingRule` producing `event_log_202601`), tenant-based sharding, or consistent hashing.
- **Integrating with `gf gen dao` (`shardingPattern`)**: Configure `shardingPattern` in `hack/config.yaml` so `gf gen dao` merges sharded tables (`orders_0`, `orders_1`, ...) into a single `dao.Orders` package with a pre-wired sharding `ModelHandler`:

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
When `shardingPattern` contains overlapping prefixes (such as `orders_?` and `orders_item_?`), `gf gen dao` automatically sorts patterns by specificity (longer patterns matched first), so declaration order does not matter.
:::

### 2. Partitioned Table Queries (`Model.Partition`)

`Model.Partition(partitions ...string)` restricts a `SELECT` statement to specific table partitions:

```go
var rows []AccessLogEntity
err := mysqlDB.Model("access_log").
    Ctx(ctx).
    Partition("p202601", "p202602").
    As("l").
    OrderAsc("l.id").
    Scan(&rows)
// Generated SQL:
// SELECT * FROM `access_log` PARTITION (`p202601`,`p202602`) AS `l` ORDER BY `l`.`id` ASC
```

Key behaviors in `GoFrame v2.10.6`:

1. **Driver Support**: `contrib/drivers/mysql/v2` implements `FormatPartitionClause`, which is also inherited by drivers embedding `*mysql.Driver` (`MariaDB`, `TiDB`, `OceanBase`). Drivers without partition selection syntax (such as `SQLite`) leave `Partition()` inert without emitting invalid SQL.
2. **SELECT-Only Write Protection**: On drivers that implement `FormatPartitionClause`, executing `Insert`, `Update`, or `Delete` with `Partition()` is explicitly refused with `gcode.CodeNotSupported`, preventing accidental full-table mutations across unnamed partitions.
3. **Identifier Escaping**: Pass bare partition identifiers (e.g., `"p202601"`, without surrounding backticks); the driver quotes and escapes them safely.

### 3. Transaction Propagation, Isolation Levels & Read-Only Mode (`TxOptions`)

Use `db.TransactionWithOptions(ctx, gdb.TxOptions{...}, fn)` for fine-grained transaction control:

| `Propagation` Constant | Behavior |
| --- | --- |
| `gdb.PropagationNested` (default) | Starts a nested `SAVEPOINT` if already inside a transaction (inner rollback does not roll back outer work), or starts a new transaction otherwise. Also used when `TxOptions.Propagation` is empty. |
| `gdb.PropagationRequired` | Joins the existing transaction directly (no `SAVEPOINT`), or starts a new transaction if none exists. |
| `gdb.PropagationRequiresNew` | Suspends the current transaction (clears it from `ctx`) and starts an independent new transaction. |
| `gdb.PropagationSupports` | Executes within the existing transaction if present; otherwise executes non-transactionally. |
| `gdb.PropagationNotSupported` | Suspends any existing transaction and executes non-transactionally. |
| `gdb.PropagationMandatory` | Requires an existing transaction; returns `gcode.CodeInvalidOperation` if none is active. |
| `gdb.PropagationNever` | Requires no active transaction; returns `gcode.CodeInvalidOperation` if called inside one. |

Additional `TxOptions` controls:
- `Isolation`: Sets standard `sql.IsolationLevel` (e.g., `sql.LevelReadCommitted`, `sql.LevelRepeatableRead`, `sql.LevelSerializable`); zero value uses the database default.
- `ReadOnly`: Marks the transaction as read-only (enforced by databases such as `MySQL` and `PostgreSQL`).
- `db.BeginWithOptions(ctx, opts)`: Starts a manual transaction with custom isolation/read-only options for explicit `Commit()` / `Rollback()`.

### 4. Multi-Driver Integration (`contrib/drivers/*`)

Import the required official driver package anonymously and configure its connection group in `config.yaml`:

| Database | Driver Import Path | `link` Prefix |
| --- | --- | --- |
| `MySQL` | `github.com/gogf/gf/contrib/drivers/mysql/v2` | `mysql:` |
| `PostgreSQL` | `github.com/gogf/gf/contrib/drivers/pgsql/v2` | `pgsql:` |
| `SQLite` (Pure Go) | `github.com/gogf/gf/contrib/drivers/sqlite/v2` | `sqlite:` |
| `SQLite` (CGO) | `github.com/gogf/gf/contrib/drivers/sqlitecgo/v2` | `sqlite:` |
| `SQL Server` | `github.com/gogf/gf/contrib/drivers/mssql/v2` | `mssql:` |
| `Oracle` | `github.com/gogf/gf/contrib/drivers/oracle/v2` | `oracle:` |
| `ClickHouse` | `github.com/gogf/gf/contrib/drivers/clickhouse/v2` | `clickhouse:` |
| `MariaDB` | `github.com/gogf/gf/contrib/drivers/mariadb/v2` | `mariadb:` |
| `TiDB` | `github.com/gogf/gf/contrib/drivers/tidb/v2` | `tidb:` |
| `OceanBase` | `github.com/gogf/gf/contrib/drivers/oceanbase/v2` | `oceanbase:` |
| `DM` | `github.com/gogf/gf/contrib/drivers/dm/v2` | `dm:` |
| `GaussDB` | `github.com/gogf/gf/contrib/drivers/gaussdb/v2` | `gaussdb:` |

## Notes

- When using `DO` structs for `Insert` or `Update`, embed `g.Meta` with `orm:"table:..., do:true"` (automatically generated by `gf gen dao`) so GoFrame ORM omits unset `nil` fields instead of overwriting columns with `NULL`.
- `SQLite` allows only a single active writer per database file: nesting a `PropagationRequiresNew` write transaction on the same SQLite file triggers `database is locked`. This example demonstrates same-DB `REQUIRES_NEW` snapshot isolation on reads and independent audit commits via the separate `audit` database group; on `MySQL` and `PostgreSQL`, concurrent `REQUIRES_NEW` writes work on the same database directly.
- `ShardingSchemaConfig` currently routes schemas within the same database configuration node; cross-instance sharding should be modeled with named database configuration groups.
