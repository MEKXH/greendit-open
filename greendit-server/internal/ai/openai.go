// Package ai 提供 AI 服务的统一抽象层
// OpenAI 实现 - 使用官方 SDK 调用 OpenAI API
package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

// OpenAIProvider OpenAI 官方 SDK 实现
// 支持 OpenAI API 兼容的第三方服务商（如 DeepSeek 通过配置 BaseURL）
type OpenAIProvider struct {
	client       openai.Client
	model        string
	config       *Config
	providerName string // 允许 DeepSeek 复用时覆盖
}

// NewOpenAIProvider 创建 OpenAI Provider
// 参数：cfg - AI 提供商配置（API Key、模型、BaseURL 等）
// 返回：配置好的 OpenAI Provider 实例
func NewOpenAIProvider(cfg *Config) *OpenAIProvider {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &OpenAIProvider{
		client:       openai.NewClient(opts...),
		model:        cfg.Model,
		config:       cfg,
		providerName: "openai",
	}
}

// Name 返回提供商名称（openai 或由 DeepSeek 等复用方覆盖）
func (p *OpenAIProvider) Name() string { return p.providerName }

// Model 返回当前使用的模型名称
func (p *OpenAIProvider) Model() string { return p.model }

// GenerateReply 生成 AI 回复（评论场景）
// 使用系统提示词和Post/评论上下文生成回复Content
// 参数：ctx - 上下文；req - 生成请求（包含帖子信息、评论链、触发评论等）
// 返回：生成响应（Content、token 消耗、模型名称、处理耗时）或错误
func (p *OpenAIProvider) GenerateReply(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	start := time.Now()

	maxTokens := int64(req.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = int64(p.config.MaxTokens)
	}

	userContent := buildUserContent(req)

	params := openai.ChatCompletionNewParams{
		Model: p.model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.SystemMessage(req.SystemPrompt),
			openai.UserMessage(userContent),
		},
		MaxCompletionTokens: openai.Int(maxTokens),
		Temperature:         openai.Float(p.config.Temperature),
	}

	resp, err := p.client.Chat.Completions.New(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("%s API 调用失败: %w", p.providerName, err)
	}

	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("%s 未返回有效回复", p.providerName)
	}

	return &GenerateResponse{
		Content:       StripThinkTags(resp.Choices[0].Message.Content),
		TokensUsed:    int(resp.Usage.TotalTokens),
		Model:         resp.Model,
		ProcessTimeMs: int(time.Since(start).Milliseconds()),
	}, nil
}

// Chat 多轮对话（客服场景）
// 支持完整的对话历史，包括 system、user、assistant 消息
// 参数：ctx - 上下文；req - 多轮对话请求（包含对话历史）
// 返回：生成响应（Content、token 消耗、模型名称、处理耗时）或错误
func (p *OpenAIProvider) Chat(ctx context.Context, req *ChatRequest) (*GenerateResponse, error) {
	start := time.Now()

	maxTokens := int64(req.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = int64(p.config.MaxTokens)
	}

	msgs := make([]openai.ChatCompletionMessageParamUnion, 0, len(req.Messages))
	for _, m := range req.Messages {
		switch m.Role {
		case "system":
			msgs = append(msgs, openai.SystemMessage(m.Content))
		case "user":
			msgs = append(msgs, openai.UserMessage(m.Content))
		case "assistant":
			msgs = append(msgs, openai.AssistantMessage(m.Content))
		}
	}

	resp, err := p.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:               p.model,
		Messages:            msgs,
		MaxCompletionTokens: openai.Int(maxTokens),
		Temperature:         openai.Float(p.config.Temperature),
	})
	if err != nil {
		return nil, fmt.Errorf("%s Chat API 调用失败: %w", p.providerName, err)
	}
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("%s Chat 未返回有效回复", p.providerName)
	}

	return &GenerateResponse{
		Content:       StripThinkTags(resp.Choices[0].Message.Content),
		TokensUsed:    int(resp.Usage.TotalTokens),
		Model:         resp.Model,
		ProcessTimeMs: int(time.Since(start).Milliseconds()),
	}, nil
}

// buildUserContent 构建用户消息内容（OpenAI 和 DeepSeek 共用）
func buildUserContent(req *GenerateRequest) string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("## 帖子标题\n%s\n\n", req.PostTitle))

	if req.PostContent != "" {
		content := req.PostContent
		if len(content) > 2000 {
			content = content[:2000] + "..."
		}
		b.WriteString(fmt.Sprintf("## 帖子内容\n%s\n\n", content))
	}

	if len(req.CommentChain) > 0 {
		b.WriteString("## 评论链上下文\n")
		for _, c := range req.CommentChain {
			b.WriteString(fmt.Sprintf("**%s**: %s\n", c.Username, c.Content))
		}
		b.WriteString("\n")
	}

	b.WriteString(fmt.Sprintf("## 当前需要回复的评论\n**%s**: %s\n", req.TriggerUser, req.TriggerComment))
	b.WriteString(fmt.Sprintf("\n请以 %s 的身份回复上述评论。", req.BotName))

	return b.String()
}
