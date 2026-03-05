// Package community 提供社区相关的应用层服务与用例实现
// 包含Community创建、更新等输入校验逻辑
package community

import (
	domaincommunity "greendit-server/internal/domain/community"
	"greendit-server/internal/errx"
)

// validateCreateInput 校验创建社区输入
func validateCreateInput(input domaincommunity.CreateInput) error {
	// 使用实体方法校验 Name
	tempCommunity := &domaincommunity.Community{Name: input.Name}
	if err := tempCommunity.ValidateName(); err != nil {
		return errx.NewValidationError(err.Error())
	}

	if err := domaincommunity.ValidateTitle(input.Title); err != nil {
		return errx.NewValidationError(err.Error())
	}

	if err := domaincommunity.ValidateDescription(input.Description); err != nil {
		return errx.NewValidationError(err.Error())
	}

	if err := domaincommunity.ValidateRules(input.Rules); err != nil {
		return errx.NewValidationError(err.Error())
	}

	return nil
}

// validateUpdateInput 校验更新社区输入，返回清理后的更新字段
func validateUpdateInput(updates map[string]interface{}) (map[string]interface{}, error) {
	cleaned, err := domaincommunity.ValidateUpdateFields(updates)
	if err != nil {
		return nil, errx.NewValidationError(err.Error())
	}

	// 逐个校验字段值
	if title, ok := cleaned["title"].(string); ok {
		if err := domaincommunity.ValidateTitle(title); err != nil {
			return nil, errx.NewValidationError(err.Error())
		}
	}

	if desc, ok := cleaned["description"].(string); ok {
		if err := domaincommunity.ValidateDescription(desc); err != nil {
			return nil, errx.NewValidationError(err.Error())
		}
	}

	if rules, ok := cleaned["rules"].(string); ok {
		if err := domaincommunity.ValidateRules(rules); err != nil {
			return nil, errx.NewValidationError(err.Error())
		}
	}

	return cleaned, nil
}
