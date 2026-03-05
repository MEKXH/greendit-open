// Package auth 提供认证相关的应用层服务与用例实现
// 包含User注册、登录、令牌刷新等核心认证功能
package auth

import (
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/errx"
)

// validateRegisterInput 校验注册输入
func validateRegisterInput(input domainuser.RegisterInput) error {
	if err := domainuser.ValidateUsername(input.Username); err != nil {
		return errx.NewValidationError(err.Error())
	}
	if err := domainuser.ValidateEmail(input.Email); err != nil {
		return errx.NewValidationError(err.Error())
	}
	if err := domainuser.ValidatePassword(input.Password); err != nil {
		return errx.NewValidationError(err.Error())
	}
	if err := domainuser.ValidatePasswordComplexity(input.Password); err != nil {
		return errx.NewValidationError(err.Error())
	}
	return nil
}

// validateLoginInput 校验登录输入
func validateLoginInput(input domainuser.LoginInput) error {
	if input.Username == "" {
		return errx.NewValidationError("用户名不能为空")
	}
	if input.Password == "" {
		return errx.NewValidationError("密码不能为空")
	}
	return nil
}
