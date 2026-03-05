// Package post 定义帖子领域实体与核心行为
package post

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// 领域约束常量
const (
	// TitleMaxLength 标题最大长度限制
	TitleMaxLength = 200
	// ContentMaxLength 内容最大长度限制
	ContentMaxLength = 20000
	// BlockTitleMaxLength 内容块标题最大长度限制
	BlockTitleMaxLength = 300
	// MaxContentBlocks 单篇帖子允许的最大内容块数量
	MaxContentBlocks = 50
)

// 领域错误（单一真源）
var (
	// ErrTitleEmpty 标题为空时返回的错误
	ErrTitleEmpty = errors.New("帖子标题不能为空")
	// ErrTitleTooLong 标题过长时返回的错误
	ErrTitleTooLong = errors.New("帖子标题长度超限")
	// ErrNoContentBlocks 内容块为空时返回的错误
	ErrNoContentBlocks = errors.New("帖子至少需要一个内容块")
	// ErrTooManyBlocks 内容块数量超限时返回的错误
	ErrTooManyBlocks = errors.New("内容块数量超限")
	// ErrInvalidBlockType 无效内容块类型时返回的错误
	ErrInvalidBlockType = errors.New("不支持的内容块类型")
	// ErrContentTooLong 内容过长时返回的错误
	ErrContentTooLong = errors.New("内容块内容长度超限")
	// ErrBlockTitleTooLong 内容块标题过长时返回的错误
	ErrBlockTitleTooLong = errors.New("内容块标题长度超限")
	// ErrNoValidUpdateField 没有可更新字段时返回的错误
	ErrNoValidUpdateField = errors.New("没有有效的更新字段")
)

// allowedBlockTypes 合法的内容块类型集合
var allowedBlockTypes = map[ContentBlockType]struct{}{
	BlockTypeText:  {},
	BlockTypeImage: {},
	BlockTypeVideo: {},
	BlockTypeLink:  {},
	BlockTypePoll:  {},
}

// IsValidBlockType 判断内容块类型是否合法
func IsValidBlockType(t ContentBlockType) bool {
	_, ok := allowedBlockTypes[t]
	return ok
}

// NormalizeTitle 规范化帖子标题
func NormalizeTitle(title string) string {
	return strings.TrimSpace(title)
}

// ValidateTitle 校验帖子标题
func ValidateTitle(title string) error {
	t := NormalizeTitle(title)
	if t == "" {
		return ErrTitleEmpty
	}
	if utf8.RuneCountInString(t) > TitleMaxLength {
		return ErrTitleTooLong
	}
	return nil
}

// ValidateContentBlocks 校验内容块列表（创建与更新共用）
func ValidateContentBlocks(blocks []ContentBlockInput) error {
	if len(blocks) == 0 {
		return ErrNoContentBlocks
	}
	if len(blocks) > MaxContentBlocks {
		return ErrTooManyBlocks
	}
	for _, b := range blocks {
		if !IsValidBlockType(b.Type) {
			return ErrInvalidBlockType
		}
		if (b.Type == BlockTypeText || b.Type == BlockTypeLink) && utf8.RuneCountInString(b.Content) > ContentMaxLength {
			return ErrContentTooLong
		}
		if utf8.RuneCountInString(b.Title) > BlockTitleMaxLength {
			return ErrBlockTitleTooLong
		}
	}
	return nil
}

// AllowedUpdateFields 帖子允许更新的字段白名单
var AllowedUpdateFields = map[string]struct{}{
	"title":   {},
	"summary": {},
}

// ValidateUpdateFields 校验更新字段映射，返回清理后的映射
// 仅保留白名单内的字段；若有效字段为Empty且无Content块更新，返回 ErrNoValidUpdateField
func ValidateUpdateFields(updates map[string]interface{}, hasContentBlocks bool) (map[string]interface{}, error) {
	cleaned := make(map[string]interface{}, len(updates))
	for k, v := range updates {
		if _, ok := AllowedUpdateFields[k]; ok {
			cleaned[k] = v
		}
	}
	if len(cleaned) == 0 && !hasContentBlocks {
		return nil, ErrNoValidUpdateField
	}
	return cleaned, nil
}

// Post 帖子领域实体（聚合根）
// 该实体不依赖任何基础设施或框架类型
type Post struct {
	ID            uint           // 帖子唯一标识
	Title         string         // 帖子标题
	Summary       string         // 帖子摘要（可选，自动生成或手动填写）
	ContentBlocks []ContentBlock // 内容块列表（支持文本、图片、视频、链接、投票）
}

// HasContentType 检查帖子是否包含指定类型的内容块
func (p *Post) HasContentType(blockType ContentBlockType) bool {
	for _, block := range p.ContentBlocks {
		if block.Type == blockType {
			return true
		}
	}
	return false
}

// GetContentBlocks 获取指定类型的所有内容块
func (p *Post) GetContentBlocks(blockType ContentBlockType) []ContentBlock {
	blocks := make([]ContentBlock, 0)
	for _, block := range p.ContentBlocks {
		if block.Type == blockType {
			blocks = append(blocks, block)
		}
	}
	return blocks
}

// GetFirstContentBlock 获取第一个指定类型的内容块
func (p *Post) GetFirstContentBlock(blockType ContentBlockType) *ContentBlock {
	for i := range p.ContentBlocks {
		if p.ContentBlocks[i].Type == blockType {
			return &p.ContentBlocks[i]
		}
	}
	return nil
}

// GenerateSummary 自动生成帖子摘要
// 从Content块中提取文本Content作为摘要
func (p *Post) GenerateSummary() string {
	const maxSummaryLength = 200
	var summary string

	// 优先从文本块提取摘要
	for _, block := range p.ContentBlocks {
		if block.Type == BlockTypeText && block.Content != "" {
			summary = block.Content
			break
		}
	}

	// 如果没有文本块，从链接块的Description提取
	if summary == "" {
		for _, block := range p.ContentBlocks {
			if block.Type == BlockTypeLink && block.Content != "" {
				summary = block.Content
				break
			}
		}
	}

	// 截断到指定长度
	if len(summary) > maxSummaryLength {
		summary = summary[:maxSummaryLength] + "..."
	}

	return summary
}
