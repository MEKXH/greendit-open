// Package dto Bot 相关的数据传输对象
package dto

// BotInfoResponse Bot 信息响应
// 用于返回 Bot 的基本配置和身份信息
type BotInfoResponse struct {
	ID       uint   `json:"id"`       // Bot 用户ID
	Username string `json:"username"` // Bot 用户名
	Avatar   string `json:"avatar"`   // Bot 头像URL
	Bio      string `json:"bio"`      // Bot 简介
	Provider string `json:"provider"` // AI 服务提供商（如 openai、anthropic）
	Model    string `json:"model"`    // 使用的模型名称（如 gpt-4、claude-3）
}

// BotStatsResponse Bot 统计响应
// 用于返回 Bot 的交互统计和性能指标
type BotStatsResponse struct {
	TotalInteractions int     `json:"total_interactions"`   // 总交互次数
	SuccessCount      int     `json:"success_count"`        // 成功次数
	FailedCount       int     `json:"failed_count"`         // 失败次数
	SuccessRate       float64 `json:"success_rate"`         // 成功率（0-1）
	AvgResponseTimeMs int     `json:"avg_response_time_ms"` // 平均响应时间（毫秒）
	TotalTokensUsed   int     `json:"total_tokens_used"`    // 总消耗 Token 数
}
