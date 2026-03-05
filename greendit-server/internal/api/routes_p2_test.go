// Package api 提供API路由设置功能
// 包含路由相关的单元测试
package api

import (
	"testing"

	"greendit-server/internal/infra/config"
)

func TestBuildSwaggerHost(t *testing.T) {
	cfg := &config.Config{}
	cfg.Server.Host = ""
	cfg.Server.Port = "8080"

	got := buildSwaggerHost(cfg)
	if got != "localhost:8080" {
		t.Fatalf("expected localhost:8080, got %s", got)
	}
}

func TestSetupRoutes_ReturnsErrorInsteadOfPanic(t *testing.T) {
	cfg := &config.Config{}
	cfg.Server.Port = "8080"
	cfg.CORS.AllowOrigins = []string{"http://localhost:3000"}
	cfg.Redis.Enabled = false
	cfg.RabbitMQ.Enabled = false
	// keep COS empty to trigger service manager init error

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("expected SetupRoutes to return error, got panic: %v", r)
		}
	}()

	_, _, _, err := SetupRoutes(nil, cfg, "test")
	if err == nil {
		t.Fatalf("expected non-nil error when dependencies cannot initialize")
	}
}
