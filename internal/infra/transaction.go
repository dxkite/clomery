package infra

import (
	"clomery/pkg/database"
)

// NewTransactionManager 创建事务管理器实例
func NewTransactionManager(persistence *Persistence) database.TransactionManager {
	return database.NewTransactionManager(persistence.DB)
}
