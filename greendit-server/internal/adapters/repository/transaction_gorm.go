// Package repository 提供GORM数据库事务管理实现
package repository

import (
	"context"
	"greendit-server/internal/ports"

	"gorm.io/gorm"
)

// txKey 用于在Context中存储事务对象的键
type txKey struct{}

// gormTransactionManager GORM 事务管理器实现
// 支持在事务中执行函数，并将事务对象通过Context传递
type gormTransactionManager struct {
	db *gorm.DB
}

// NewTransactionManager 创建新的 GORM 事务管理器
func NewTransactionManager(db *gorm.DB) ports.TransactionManager {
	return &gormTransactionManager{db: db}
}

// Execute 在事务中执行函数，并将事务对象注入 context
func (m *gormTransactionManager) Execute(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 将事务对象注入 context
		txCtx := context.WithValue(ctx, txKey{}, tx)
		return fn(txCtx)
	})
}

// GetTxFromContext 从 context 中获取事务对象
func GetTxFromContext(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(txKey{}).(*gorm.DB); ok {
		return tx
	}
	return defaultDB.WithContext(ctx)
}
