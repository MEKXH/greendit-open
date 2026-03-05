// Package ai 提供 AI 服务的统一抽象层
// Anthropic Claude 实现 - 使用官方 SDK 调用 Claude API
package ai

import (
	"context"
	"fmt"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// ClaudeProvider Anthropic Claude API 实现
// 使用 Anthropic 官方 SDK 调用 Claude 系列模型
type ClaudeProvider struct {
	client anthropic.Client
	model  string
	config *Config
}

// NewClaudeProvider 创建 Claude Provider
// 参数：cfg - AI 提供商配置（API Key、模型、BaseURL 等）
// 返回：配置好的 Claude Provider 实例
func NewClaudeProvider(cfg *Config) *ClaudeProvider {
	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
	}
	if cfg.BaseURL != "" {
		opts = append(opts, option.WithBaseURL(cfg.BaseURL))
	}
	return &ClaudeProvider{
		client: anthropic.NewClient(opts...),
		model:  cfg.Model,
		config: cfg,
	}
}

// Name 返回提供商名称
func (p *ClaudeProvider) Name() string { return "claude" }

// Model 返回当前使用的模型名称
func (p *ClaudeProvider) Model() string { return p.model }

// Chat 多轮对话（客服场景）
// 支持完整的对话历史，包括 system、user、assistant 消息
// Claude 使用 system 参数传递系统提示词，与 OpenAI 格式略有不同
// 参数：ctx - 上下文；req - 多轮对话请求（包含对话历史）
// 返回：生成响应（Content、token 消耗、模型名称、处理耗时）或错误
func (p *ClaudeProvider) Chat(ctx context.Context, req *ChatRequest) (*GenerateResponse, error) {
	start := time.Now()

	maxTokens := int64(req.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = int64(p.config.MaxTokens)
	}

	// 分离 system 消息和对话消息
	var systemBlocks []anthropic.TextBlockParam
	var msgs []anthropic.MessageParam
	for _, m := range req.Messages {
		switch m.Role {
		case "system":
			systemBlocks = append(systemBlocks, anthropic.TextBlockParam{Text: m.Content})
		case "user":
			msgs = append(msgs, anthropic.MessageParam{
				Role: anthropic.MessageParamRoleUser,
				Content: []anthropic.ContentBlockParamUnion{
					{OfText: &anthropic.TextBlockParam{Text: m.Content}},
				},
			})
		case "assistant":
			msgs = append(msgs, anthropic.MessageParam{
				Role: anthropic.MessageParamRoleAssistant,
				Content: []anthropic.ContentBlockParamUnion{
					{OfText: &anthropic.TextBlockParam{Text: m.Content}},
				},
			})
		}
	}

	resp, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:       anthropic.Model(p.model),
		MaxTokens:   maxTokens,
		System:      systemBlocks,
		Messages:    msgs,
		Temperature: anthropic.Float(p.config.Temperature),
	})
	if err != nil {
		return nil, fmt.Errorf("claude Chat API 调用失败: %w", err)
	}

	var content string
	for _, block := range resp.Content {
		if block.Type == "text" {
			content += block.Text
		}
	}

	return &GenerateResponse{
		Content:       StripThinkTags(content),
		TokensUsed:    int(resp.Usage.InputTokens + resp.Usage.OutputTokens),
		Model:         string(resp.Model),
		ProcessTimeMs: int(time.Since(start).Milliseconds()),
	}, nil
}

// GenerateReply 生成 AI 回复（评论场景）
// 使用系统提示词和Post/评论上下文生成回复Content
// 参数：ctx - 上下文；req - 生成请求（包含帖子信息、评论链、触发评论等）
// 返回：生成响应（Content、token 消耗、模型名称、处理耗时）或错误
func (p *ClaudeProvider) GenerateReply(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	start := time.Now()

	maxTokens := int64(req.MaxTokens)
	if maxTokens <= 0 {
		maxTokens = int64(p.config.MaxTokens)
	}

	userContent := buildUserContent(req)

	resp, err := p.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(p.model),
		MaxTokens: maxTokens,
		System: []anthropic.TextBlockParam{
			{Text: req.SystemPrompt},
		},
		Messages: []anthropic.MessageParam{
			{
				Role: anthropic.MessageParamRoleUser,
				Content: []anthropic.ContentBlockParamUnion{
					{OfText: &anthropic.TextBlockParam{Text: userContent}},
				},
			},
		},
		Temperature: anthropic.Float(p.config.Temperature),
	})
	if err != nil {
		return nil, fmt.Errorf("claude API 调用失败: %w", err)
	}

	var content string
	for _, block := range resp.Content {
		if block.Type == "text" {
			content += block.Text
		}
	}

	return &GenerateResponse{
		Content:       StripThinkTags(content),
		TokensUsed:    int(resp.Usage.InputTokens + resp.Usage.OutputTokens),
		Model:         string(resp.Model),
		ProcessTimeMs: int(time.Since(start).Milliseconds()),
	}, nil
}
