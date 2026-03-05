// Package post 提供帖子相关的应用层服务与用例实现
// 包含Post创建、更新等输入校验逻辑
package post

import (
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/errx"
)

// CreateInput 创建帖子用例的输入参数
type CreateInput struct {
	Input    domainpost.CreateInput
	TagNames []string
}

// UpdateInput 更新帖子用例的输入参数
type UpdateInput struct {
	PostID        uint
	UserID        uint
	Updates       map[string]interface{}
	ContentBlocks []domainpost.ContentBlockInput // nil 表示不更新内容块
	TagNames      []string                       // nil 表示不更新标签；空切片表示清除标签
}

// validateCreateInput 校验创建帖子输入
// 规范化Title → 校验标题 → 校验内容块
func validateCreateInput(input CreateInput) error {
	input.Input.Title = domainpost.NormalizeTitle(input.Input.Title)
	if err := domainpost.ValidateTitle(input.Input.Title); err != nil {
		return errx.NewValidationError(err.Error())
	}
	if err := domainpost.ValidateContentBlocks(input.Input.ContentBlocks); err != nil {
		return errx.NewValidationError(err.Error())
	}
	return nil
}

// prepareSummary 若 Summary 为空，则利用领域实体自动生成摘要；否则返回原值
func prepareSummary(input domainpost.CreateInput) string {
	if input.Summary != "" {
		return input.Summary
	}
	blocks := make([]domainpost.ContentBlock, len(input.ContentBlocks))
	for i, b := range input.ContentBlocks {
		blocks[i] = domainpost.ContentBlock{
			Type:    b.Type,
			Content: b.Content,
			Title:   b.Title,
		}
	}
	post := &domainpost.Post{ContentBlocks: blocks}
	return post.GenerateSummary()
}

// validateUpdateInput 校验更新帖子输入，返回清理后的更新映射
// 过滤非白名单字段 → 校验至少有一个有效更新 → 若有内容块则校验内容块
func validateUpdateInput(input UpdateInput) (map[string]interface{}, error) {
	hasBlocks := len(input.ContentBlocks) > 0
	cleaned, err := domainpost.ValidateUpdateFields(input.Updates, hasBlocks)
	if err != nil {
		return nil, errx.NewValidationError(err.Error())
	}
	if hasBlocks {
		if err := domainpost.ValidateContentBlocks(input.ContentBlocks); err != nil {
			return nil, errx.NewValidationError(err.Error())
		}
	}
	return cleaned, nil
}
