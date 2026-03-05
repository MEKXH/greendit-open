// Package repository 提供数据访问层的错误处理辅助函数
package repository

import "greendit-server/internal/errx"

// newNotFoundError 创建资源不存在错误
func newNotFoundError(message string) *errx.ServiceError {
	return errx.NewNotFoundError(message)
}

// newUnauthorizedError 创建未授权错误
func newUnauthorizedError(message string) *errx.ServiceError {
	return errx.NewUnauthorizedError(message)
}

// newForbiddenError 创建禁止访问错误
func newForbiddenError(message string) *errx.ServiceError {
	return errx.NewForbiddenError(message)
}

// newValidationError 创建验证错误
func newValidationError(message string) *errx.ServiceError {
	return errx.NewValidationError(message)
}

// newDuplicateError 创建重复资源错误
func newDuplicateError(message string) *errx.ServiceError {
	return errx.NewDuplicateError(message)
}

// newInternalError 创建内部错误（可包含原始错误信息）
func newInternalError(message string, originalError error) *errx.ServiceError {
	if originalError == nil {
		return errx.NewInternalError(message)
	}
	return errx.NewInternalErrorWithDetails(message, originalError)
}
