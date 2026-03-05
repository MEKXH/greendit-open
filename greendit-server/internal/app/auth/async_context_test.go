// Package auth 提供认证相关的应用层服务与用例实现
// 包含User注册、登录、令牌刷新等核心认证功能
package auth

import (
	"context"
	"testing"
	"time"
)

type contextKey string

func TestDeriveAsyncTaskContext_PreservesValuesAndDeadline(t *testing.T) {
	parent := context.WithValue(context.Background(), contextKey("request_id"), "req-123")

	ctx, cancel := deriveAsyncTaskContext(parent, 2*time.Second)
	defer cancel()

	if got := ctx.Value(contextKey("request_id")); got != "req-123" {
		t.Fatalf("expected propagated value req-123, got %v", got)
	}

	if _, ok := ctx.Deadline(); !ok {
		t.Fatalf("expected derived context to have deadline")
	}
}

func TestDeriveAsyncTaskContext_NotCanceledWithParent(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	ctx, cancel := deriveAsyncTaskContext(parent, time.Second)
	defer cancel()

	cancelParent()

	select {
	case <-ctx.Done():
		t.Fatalf("expected derived context to outlive parent cancellation")
	case <-time.After(20 * time.Millisecond):
	}
}
