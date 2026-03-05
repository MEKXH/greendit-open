// Package comment 提供评论相关的应用层服务与用例实现
// 包含评论创建、更新等输入校验逻辑
package comment

import (
	domaincomment "greendit-server/internal/domain/comment"
	"greendit-server/internal/errx"
)

// validateCreateInput 校验创建评论输入
func validateCreateInput(input domaincomment.CreateInput) error {
	if err := domaincomment.ValidateContent(input.Content); err != nil {
		return errx.NewValidationError(err.Error())
	}
	return nil
}

// validateUpdateInput 校验更新评论内容
func validateUpdateInput(content string) error {
	if err := domaincomment.ValidateContent(content); err != nil {
		return errx.NewValidationError(err.Error())
	}
	return nil
}
