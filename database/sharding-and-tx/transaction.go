// Copyright GoFrame Author(https://goframe.org). All Rights Reserved.
//
// This Source Code Form is subject to the terms of the MIT License.
// If a copy of the MIT was not distributed with this file,
// You can obtain one at https://github.com/gogf/gf.

package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

// AccountDO represents a typed DO struct for account table operations.
type AccountDO struct {
	g.Meta  `orm:"table:account, do:true"`
	Id      any
	Name    any
	Balance any
}

// AccountEntity represents a scanned account row.
type AccountEntity struct {
	Id      int64  `json:"id"`
	Name    string `json:"name"`
	Balance int64  `json:"balance"`
}

// AuditLogDO represents a typed DO struct for independent audit log writes.
type AuditLogDO struct {
	g.Meta `orm:"table:audit_log, do:true"`
	Id     any
	Action any
	Detail any
}

// AuditLogEntity represents a scanned audit log row.
type AuditLogEntity struct {
	Id     int64  `json:"id"`
	Action string `json:"action"`
	Detail string `json:"detail"`
}

// demoTransactions demonstrates all 7 transaction propagation modes, isolation levels,
// read-only transactions, and BeginWithOptions in GoFrame v2.10.6.
func demoTransactions(ctx context.Context, db gdb.DB, auditDB gdb.DB) error {
	fmt.Println("=== 3. Advanced Transactions (TxOptions & Propagation) ===")

	if err := initTxTables(ctx, db, auditDB); err != nil {
		return err
	}

	// 3.1 PropagationNested (Default): inner rollback rolls back ONLY to the savepoint;
	// outer transaction continues and commits its own changes.
	err := db.TransactionWithOptions(ctx, gdb.TxOptions{
		Propagation: gdb.PropagationNested, // Equivalent to empty Propagation (default since v2.10.4)
	}, func(ctx context.Context, tx gdb.TX) error {
		_, err := tx.Model("account").Ctx(ctx).Data(AccountDO{
			Id:      1,
			Name:    "Alice",
			Balance: 1000,
		}).Insert()
		if err != nil {
			return err
		}

		// Inner nested savepoint fails and rolls back only Bob's insert.
		nestedErr := db.TransactionWithOptions(ctx, gdb.TxOptions{
			Propagation: gdb.PropagationNested,
		}, func(ctx context.Context, nestedTx gdb.TX) error {
			_, err := nestedTx.Model("account").Ctx(ctx).Data(AccountDO{
				Id:      2,
				Name:    "Bob-RolledBack",
				Balance: 500,
			}).Insert()
			if err != nil {
				return err
			}
			return gerror.New("simulate inner step failure")
		})
		fmt.Printf("  [NESTED]        Inner savepoint rolled back: %v\n", nestedErr)
		return nil
	})
	if err != nil {
		return err
	}

	// 3.2 PropagationRequired: joins the existing outer transaction directly (no savepoint).
	err = db.TransactionWithOptions(ctx, gdb.TxOptions{
		Propagation: gdb.PropagationRequired,
	}, func(ctx context.Context, outerTx gdb.TX) error {
		return db.TransactionWithOptions(ctx, gdb.TxOptions{
			Propagation: gdb.PropagationRequired,
		}, func(ctx context.Context, innerTx gdb.TX) error {
			sameTx := outerTx.GetSqlTX() == innerTx.GetSqlTX()
			fmt.Printf("  [REQUIRED]      Joined existing tx (same underlying sql.Tx=%v)\n", sameTx)
			_, err := innerTx.Model("account").Ctx(ctx).
				Where("id", 1).
				Data(AccountDO{Balance: 1200}).
				Update()
			return err
		})
	})
	if err != nil {
		return err
	}

	// 3.3 PropagationRequiresNew: suspends current transaction and starts an independent transaction.
	// - On the same DB (SQLite WAL), a read-only REQUIRES_NEW sees only committed state (isolation).
	// - Writing an audit log to a dedicated audit DB group (or on MySQL/PostgreSQL on the same DB)
	//   persists even when the outer business transaction rolls back.
	outerErr := db.TransactionWithOptions(ctx, gdb.TxOptions{
		Propagation: gdb.PropagationRequired,
	}, func(ctx context.Context, outerTx gdb.TX) error {
		_, err := outerTx.Model("account").Ctx(ctx).
			Where("id", 1).
			Data(AccountDO{Balance: 9999}).
			Update()
		if err != nil {
			return err
		}

		// Independent transaction on same DB sees committed balance (1200), not uncommitted 9999.
		err = db.TransactionWithOptions(ctx, gdb.TxOptions{
			Propagation: gdb.PropagationRequiresNew,
		}, func(ctx context.Context, independentTx gdb.TX) error {
			var acc AccountEntity
			if scanErr := independentTx.Model("account").Ctx(ctx).Where("id", 1).Scan(&acc); scanErr != nil {
				return scanErr
			}
			fmt.Printf("  [REQUIRES_NEW]  Independent tx sees committed balance=%d (uncommitted 9999 is hidden)\n", acc.Balance)
			return nil
		})
		if err != nil {
			return err
		}

		// Independent audit transaction commits even though outer transaction will return an error.
		err = auditDB.TransactionWithOptions(ctx, gdb.TxOptions{
			Propagation: gdb.PropagationRequiresNew,
		}, func(ctx context.Context, auditTx gdb.TX) error {
			_, insertErr := auditTx.Model("audit_log").Ctx(ctx).Data(AuditLogDO{
				Id:     1,
				Action: "transfer_attempt",
				Detail: "outer tx aborted due to risk check",
			}).Insert()
			return insertErr
		})
		if err != nil {
			return err
		}

		return gerror.New("risk check failed, rollback outer business tx")
	})
	fmt.Printf("  [REQUIRES_NEW]  Outer tx rolled back: %v\n", outerErr)

	// 3.4 PropagationSupports & PropagationNotSupported.
	err = db.TransactionWithOptions(ctx, gdb.TxOptions{
		Propagation: gdb.PropagationSupports,
	}, func(ctx context.Context, tx gdb.TX) error {
		fmt.Printf("  [SUPPORTS]      Outside tx: has active sql.Tx=%v\n", tx.GetSqlTX() != nil)
		var count int
		count, err = tx.Model("account").Ctx(ctx).Count()
		if err != nil {
			return err
		}
		fmt.Printf("  [SUPPORTS]      Non-transactional read count=%d\n", count)
		return nil
	})
	if err != nil {
		return err
	}

	err = db.Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		return db.TransactionWithOptions(ctx, gdb.TxOptions{
			Propagation: gdb.PropagationNotSupported,
		}, func(ctx context.Context, nonTx gdb.TX) error {
			fmt.Printf("  [NOT_SUPPORTED] Suspended outer tx: has active sql.Tx=%v\n", nonTx.GetSqlTX() != nil)
			return nil
		})
	})
	if err != nil {
		return err
	}

	// 3.5 PropagationMandatory (fails if no active tx) & PropagationNever (fails if inside active tx).
	mandatoryErr := db.TransactionWithOptions(ctx, gdb.TxOptions{
		Propagation: gdb.PropagationMandatory,
	}, func(ctx context.Context, tx gdb.TX) error {
		return nil
	})
	if gerror.Code(mandatoryErr) != gcode.CodeInvalidOperation {
		return gerror.Newf("expected CodeInvalidOperation for MANDATORY without tx, got: %v", mandatoryErr)
	}
	fmt.Printf("  [MANDATORY]     Rejected outside tx as expected: %v\n", mandatoryErr)

	neverErr := db.Transaction(ctx, func(ctx context.Context, _ gdb.TX) error {
		return db.TransactionWithOptions(ctx, gdb.TxOptions{
			Propagation: gdb.PropagationNever,
		}, func(ctx context.Context, _ gdb.TX) error {
			return nil
		})
	})
	if gerror.Code(neverErr) != gcode.CodeInvalidOperation {
		return gerror.Newf("expected CodeInvalidOperation for NEVER inside tx, got: %v", neverErr)
	}
	fmt.Printf("  [NEVER]         Rejected inside tx as expected: %v\n", neverErr)

	// 3.6 Isolation level, ReadOnly option, and manual BeginWithOptions.
	err = db.TransactionWithOptions(ctx, gdb.TxOptions{
		Isolation: sql.LevelSerializable,
		ReadOnly:  true,
	}, func(ctx context.Context, tx gdb.TX) error {
		var accounts []AccountEntity
		if scanErr := tx.Model("account").Ctx(ctx).Scan(&accounts); scanErr != nil {
			return scanErr
		}
		fmt.Printf("  [ISOLATION/RO]  Serializable ReadOnly snapshot accounts=%+v\n", accounts)
		return nil
	})
	if err != nil {
		return err
	}

	manualTx, err := db.BeginWithOptions(ctx, gdb.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return err
	}
	_, err = manualTx.Model("account").Ctx(manualTx.GetCtx()).
		Where("id", 1).
		Data(AccountDO{Balance: 1350}).
		Update()
	if err != nil {
		_ = manualTx.Rollback()
		return err
	}
	if err = manualTx.Commit(); err != nil {
		return err
	}

	// Verify final persisted states in both default DB and audit DB.
	var (
		finalAccounts []AccountEntity
		finalAudits   []AuditLogEntity
	)
	if err = db.Model("account").Ctx(ctx).Scan(&finalAccounts); err != nil {
		return err
	}
	if err = auditDB.Model("audit_log").Ctx(ctx).Scan(&finalAudits); err != nil {
		return err
	}
	fmt.Printf("  [FINAL STATE]   default.account=%+v\n", finalAccounts)
	fmt.Printf("  [FINAL STATE]   audit.audit_log=%+v\n\n", finalAudits)
	return nil
}

func initTxTables(ctx context.Context, db gdb.DB, auditDB gdb.DB) error {
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS account (
			id      INTEGER PRIMARY KEY,
			name    TEXT    NOT NULL,
			balance INTEGER NOT NULL
		);
	`)
	if err != nil {
		return err
	}
	if _, err = db.Exec(ctx, `DELETE FROM account`); err != nil {
		return err
	}

	_, err = auditDB.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS audit_log (
			id     INTEGER PRIMARY KEY,
			action TEXT NOT NULL,
			detail TEXT NOT NULL
		);
	`)
	if err != nil {
		return err
	}
	_, err = auditDB.Exec(ctx, `DELETE FROM audit_log`)
	return err
}
