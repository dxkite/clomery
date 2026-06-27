package database

import (
	"context"
	"database/sql"
	"fmt"

	"gorm.io/gorm"
)

// TransactionManager 事务管理器接口
type TransactionManager interface {
	// Transaction 在事务中执行函数
	// 如果 fn 返回 error，事务会自动回滚
	// 如果 fn 返回 nil，事务会自动提交
	Transaction(ctx context.Context, fn func(context.Context) error) error
}

// transactionManager 事务管理器实现
type transactionManager struct {
	db *gorm.DB
}

// NewTransactionManager 创建事务管理器实例
func NewTransactionManager(db *gorm.DB) TransactionManager {
	return &transactionManager{db: db}
}

// Transaction 在事务中执行函数，利用 GORM 自动处理提交和回滚。
//
// 传播语义：
//   - 无事务：开启新事务，fn 返回 nil 提交，返回 error 回滚。
//   - 已有事务：借助 GORM SavePoint 机制创建保存点，fn 返回 error 时
//     仅回滚到保存点，外层事务不受影响，可继续执行或回滚。
//
// 事务通过 *sql.Tx 存入 context，由 TxPool 在 SQL 驱动层透明注入，
// Repository 无需感知事务。
func (tm *transactionManager) Transaction(ctx context.Context, fn func(context.Context) error) error {
	if sqlTx, ok := GetTx(ctx); ok {
		// 已在事务中：构造携带 *sql.Tx 的临时 session，
		// GORM 检测到 TxCommitter 后自动走 SavePoint/RollbackTo 路径。
		session := tm.db.WithContext(ctx)
		session.Statement.ConnPool = sqlTx
		return session.Transaction(func(_ *gorm.DB) error {
			return fn(ctx)
		})
	}

	return tm.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		sqlTx, ok := tx.Statement.ConnPool.(*sql.Tx)
		if !ok {
			return fmt.Errorf("database: expected *sql.Tx in ConnPool, got %T", tx.Statement.ConnPool)
		}
		return fn(WithTx(ctx, sqlTx))
	})
}
