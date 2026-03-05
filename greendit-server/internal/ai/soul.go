// Package ai 提供 AI 服务的统一抽象层
// SOUL 人格配置 - 管理 Bot 人格系统提示词的加载与热重载
package ai

import (
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"greendit-server/internal/infra/logger"

	"go.uber.org/zap"
)

// Soul 管理 SOUL.md 人格配置的加载与热重载
type Soul struct {
	path    string
	content atomic.Value // string
	mu      sync.Mutex
}

// NewSoul 创建 Soul 实例并立即加载一次配置文件
// path 为 SOUL.md 的文件路径；若为空则使用默认路径 configs/SOUL.md
func NewSoul(path string) (*Soul, error) {
	if path == "" {
		path = filepath.Join("configs", "SOUL.md")
	}
	s := &Soul{path: path}
	if err := s.reload(); err != nil {
		return nil, err
	}
	logger.Info("SOUL 人格配置已加载", zap.String("path", path))
	return s, nil
}

// NewSoulFromString 从字符串直接创建 Soul（用于回退场景）
func NewSoulFromString(content string) (*Soul, error) {
	s := &Soul{path: "<inline>"}
	s.content.Store(content)
	return s, nil
}

// Prompt 返回当前缓存的系统提示词
func (s *Soul) Prompt() string {
	if v := s.content.Load(); v != nil {
		return v.(string)
	}
	return ""
}

// Reload 手动触发重新加载（可由外部定时器或文件监听调用）
func (s *Soul) Reload() error {
	return s.reload()
}

// reload 从文件系统重新读取 SOUL.md 配置并更新缓存
func (s *Soul) reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	s.content.Store(string(data))
	return nil
}
