// Package ctxx 提供上下文相关的辅助工具函数
package ctxx

import "context"

// OrBackground 当 ctx 为 nil 时返回 context.Background，确保始终有有效的上下文
func OrBackground(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
