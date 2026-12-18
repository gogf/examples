// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

// Package main demonstrates GoFrame v2.10.6 advanced database capabilities:
// 1. Database & table sharding (Model.Sharding, DefaultShardingRule, custom ShardingRule)
// 2. Partitioned table queries & write-guard protection (Model.Partition)
// 3. Transaction propagation (all 7 modes), isolation levels, and ReadOnly (TransactionWithOptions / BeginWithOptions)
// 4. Multi-driver & multi-group database configuration via config.yaml
package main

import (
	"fmt"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/drivers/sqlite/v2"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gfile"
)

func main() {
	var (
		ctx     = gctx.New()
		dataDir = "./data"
	)

	// Ensure local SQLite data directory exists before opening connections.
	if err := gfile.Mkdir(dataDir); err != nil {
		g.Log().Fatalf(ctx, "failed to create data directory: %+v", err)
	}

	var (
		db      = g.DB("default")
		auditDB = g.DB("audit")
	)

	if err := demoSharding(ctx, db); err != nil {
		g.Log().Fatalf(ctx, "sharding demo failed: %+v", err)
	}

	if err := demoPartition(ctx, db); err != nil {
		g.Log().Fatalf(ctx, "partition demo failed: %+v", err)
	}

	if err := demoTransactions(ctx, db, auditDB); err != nil {
		g.Log().Fatalf(ctx, "transaction demo failed: %+v", err)
	}

	fmt.Println("All database sharding, partition, and transaction demonstrations completed successfully.")
}
