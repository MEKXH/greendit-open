// Package ai 提供 AI 服务的统一抽象层
package ai

import (
	"context"
	"regexp"
	"strings"
)

// thinkTagRegex 匹配 <think>...</think> 思考链标签
var thinkTagRegex = regexp.MustCompile(`(?s)<think>.*?</think>\s*`)

// ChatMessage 多轮对话中的单条消息
type ChatMessage struct {
	Role    string // "system", "user", "assistant"
	Content string
}

// ChatRequest 多轮对话请求
type ChatRequest struct {
	Messages  []ChatMessage // 完整对话历史（含 system）
	MaxTokens int           // 最大生成 token 数（0 使用默认值）
}

// Provider AI 服务提供者接口
type Provider interface {
	// GenerateReply 生成 AI 回复（评论场景）
	GenerateReply(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error)
	// Chat 多轮对话（客服场景）
	Chat(ctx context.Context, req *ChatRequest) (*GenerateResponse, error)
	// Name 返回提供商名称
	Name() string
	// Model 返回使用的模型名称
	Model() string
}

// CommentContext 评论链中的单条评论上下文
type CommentContext struct {
	Username string
	Content  string
	IsBot    bool
}

// GenerateRequest AI 生成请求
type GenerateRequest struct {
	SystemPrompt   string           // 系统提示词
	PostTitle      string           // 帖子标题
	PostContent    string           // 帖子内容（纯文本，已截断）
	CommentChain   []CommentContext // 评论链上下文
	TriggerComment string           // 触发评论的内容
	TriggerUser    string           // 触发用户的用户名
	BotName        string           // Bot 用户名
	MaxTokens      int              // 最大生成 token 数
}

// GenerateResponse AI 生成响应
type GenerateResponse struct {
	Content       string // 生成的回复内容
	TokensUsed    int    // 消耗的 token 数
	Model         string // 实际使用的模型
	ProcessTimeMs int    // 处理耗时（毫秒）
}

// Config AI 提供商配置
type Config struct {
	Provider    string  // 提供商名称: openai, claude, deepseek
	APIKey      string  // API 密钥
	Model       string  // 模型名称
	BaseURL     string  // 自定义 API 端点（可选）
	MaxTokens   int     // 最大生成 token 数
	Temperature float64 // 温度参数
}

// StripThinkTags 移除 AI 输出中的 <think>...</think> 思考链标签
func StripThinkTags(content string) string {
	return strings.TrimSpace(thinkTagRegex.ReplaceAllString(content, ""))
}
