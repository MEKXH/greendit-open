package ports

import "context"

// TransactionManager 定义事务管理接口
type TransactionManager interface {
	// Execute 在事务中执行函数
	Execute(ctx context.Context, fn func(ctx context.Context) error) error
}
