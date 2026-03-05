// Package asyncx 提供异步任务执行的工具函数
// 支持超时控制、panic恢复和结构化日志记录
package asyncx

import (
	"context"
	"fmt"
	"time"

	"greendit-server/internal/infra/logger"

	"go.uber.org/zap"
)

// defaultTaskTimeout 异步任务的默认超时时间
const defaultTaskTimeout = 5 * time.Second

// DeriveTaskContext 创建异步任务的独立上下文
// 保留父级上下文的值，但忽略父级取消信号，并施加独立的超时控制
func DeriveTaskContext(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if parent == nil {
		parent = context.Background()
	}
	if timeout <= 0 {
		timeout = defaultTaskTimeout
	}
	return context.WithTimeout(context.WithoutCancel(parent), timeout)
}

// Launch 启动一个异步任务，内置超时控制、panic恢复和结构化日志
func Launch(parent context.Context, taskName string, timeout time.Duration, task func(ctx context.Context) error, fields ...zap.Field) {
	if task == nil {
		return
	}
	if taskName == "" {
		taskName = "unnamed_async_task"
	}

	go func() {
		ctx, cancel := DeriveTaskContext(parent, timeout)
		defer cancel()

		baseFields := append(baseTaskFields(taskName, ctx), fields...)

		defer func() {
			if recovered := recover(); recovered != nil {
				logger.Error("async task panic", append(baseFields, zap.Any("panic", recovered))...)
			}
		}()

		if err := task(ctx); err != nil {
			logger.Error("async task failed", append(baseFields, zap.Error(err))...)
		}
	}()
}

// baseTaskFields 构建异步任务的基础日志字段，包含任务名、请求ID、追踪ID等
func baseTaskFields(taskName string, ctx context.Context) []zap.Field {
	fields := []zap.Field{
		zap.String("task", taskName),
	}
	if requestID := contextValueAsString(ctx, "request_id"); requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}
	if traceID := contextValueAsString(ctx, "trace_id"); traceID != "" {
		fields = append(fields, zap.String("trace_id", traceID))
	}
	if deadline, ok := ctx.Deadline(); ok {
		fields = append(fields, zap.Time("deadline", deadline))
	}
	return fields
}

// contextValueAsString 从上下文中安全提取字符串类型的值
func contextValueAsString(ctx context.Context, key any) string {
	if ctx == nil {
		return ""
	}
	value := ctx.Value(key)
	switch v := value.(type) {
	case string:
		return v
	case fmt.Stringer:
		return v.String()
	default:
		return ""
	}
}
