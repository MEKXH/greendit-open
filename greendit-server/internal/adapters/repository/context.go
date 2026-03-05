// Package repository 提供数据访问层的仓储实现
// 负责数据库操作、缓存管理和外部服务集成
package repository

import (
	"context"

	"greendit-server/internal/ctxx"
)

// contextOrBackground 返回传入的上下文，如果为nil则返回背景上下文
// 用于确保在异步任务中始终有有效的上下文
func contextOrBackground(ctx context.Context) context.Context {
	return ctxx.OrBackground(ctx)
}
