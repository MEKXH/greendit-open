// Package ai 提供 AI 服务的统一抽象层
// DeepSeek 实现 - 复用 OpenAI 兼容 API
package ai

// DeepSeek API 基础 URL
const deepSeekBaseURL = "https://api.deepseek.com/v1"

// NewDeepSeekProvider 创建 DeepSeek Provider（复用 OpenAI 兼容 API）
// DeepSeek 使用 OpenAI 兼容的 API 格式，只需配置不同的 BaseURL 即可
// 参数：cfg - AI 提供商配置
// 返回：配置好的 DeepSeek Provider 实例（内部复用 OpenAIProvider）
func NewDeepSeekProvider(cfg *Config) *OpenAIProvider {
	cfgCopy := *cfg
	if cfgCopy.BaseURL == "" {
		cfgCopy.BaseURL = deepSeekBaseURL
	}
	p := NewOpenAIProvider(&cfgCopy)
	p.providerName = "deepseek"
	return p
}
