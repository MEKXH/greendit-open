// Package ai 提供 AI 服务的统一抽象层
// Provider 工厂 - 根据配置创建对应的 AI Provider
package ai

import "fmt"

// NewProvider 根据配置创建对应的 AI Provider
func NewProvider(cfg *Config) (Provider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("AI provider API key 不能为空")
	}

	switch cfg.Provider {
	case "openai":
		return NewOpenAIProvider(cfg), nil
	case "deepseek":
		return NewDeepSeekProvider(cfg), nil
	case "claude":
		return NewClaudeProvider(cfg), nil
	default:
		return nil, fmt.Errorf("不支持的 AI provider: %s（可选: openai, claude, deepseek）", cfg.Provider)
	}
}
