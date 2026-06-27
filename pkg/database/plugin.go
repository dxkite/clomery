package database

import (
	"context"
	"database/sql"
)

// TxKey 是存储在 context 中的事务 key 类型，避免与其他 key 冲突
type TxKey struct{}

// WithTx 将 *sql.Tx 存入 context
func WithTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, TxKey{}, tx)
}

// GetTx 从 context 获取 *sql.Tx
func GetTx(ctx context.Context) (*sql.Tx, bool) {
	if ctx == nil {
		return nil, false
	}
	tx, ok := ctx.Value(TxKey{}).(*sql.Tx)
	return tx, ok
}

// TxPool 包装 *sql.DB，在 SQL 驱动层透明注入事务。
// Repository 无需任何修改，r.db.WithContext(txCtx).XXX() 自动路由到事务连接。
type TxPool struct {
	*sql.DB
}

// NewTxPool 创建支持事务透传的连接池
func NewTxPool(db *sql.DB) *TxPool {
	return &TxPool{db}
}

func (p *TxPool) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if tx, ok := GetTx(ctx); ok {
		return tx.ExecContext(ctx, query, args...)
	}
	return p.DB.ExecContext(ctx, query, args...)
}

func (p *TxPool) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if tx, ok := GetTx(ctx); ok {
		return tx.QueryContext(ctx, query, args...)
	}
	return p.DB.QueryContext(ctx, query, args...)
}

func (p *TxPool) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	if tx, ok := GetTx(ctx); ok {
		return tx.QueryRowContext(ctx, query, args...)
	}
	return p.DB.QueryRowContext(ctx, query, args...)
}

func (p *TxPool) PrepareContext(ctx context.Context, query string) (*sql.Stmt, error) {
	if tx, ok := GetTx(ctx); ok {
		return tx.PrepareContext(ctx, query)
	}
	return p.DB.PrepareContext(ctx, query)
}

func (p *TxPool) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	return p.DB.BeginTx(ctx, opts)
}
