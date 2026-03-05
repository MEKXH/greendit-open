// Package errx 提供统一的应用层错误构造函数
package errx

import (
	"errors"
	"fmt"
	"runtime"
	"time"

	"greendit-server/internal/infra/logger"

	"go.uber.org/zap"
)

// 常见的服务错误代码
const (
	// ErrCodeNotFound 资源不存在
	ErrCodeNotFound = "NOT_FOUND"
	// ErrCodeUnauthorized 未授权访问
	ErrCodeUnauthorized = "UNAUTHORIZED"
	// ErrCodeForbidden 禁止访问
	ErrCodeForbidden = "FORBIDDEN"
	// ErrCodeValidation 参数验证失败
	ErrCodeValidation = "VALIDATION_ERROR"
	// ErrCodeDuplicate 资源重复
	ErrCodeDuplicate = "DUPLICATE_ERROR"
	// ErrCodeInternal 内部服务错误
	ErrCodeInternal = "INTERNAL_ERROR"
	// ErrCodeTimeout 请求超时
	ErrCodeTimeout = "TIMEOUT_ERROR"
	// ErrCodeRateLimit 请求频率超限
	ErrCodeRateLimit = "RATE_LIMIT_ERROR"
	// ErrCodeUnavailable 服务不可用
	ErrCodeUnavailable = "SERVICE_UNAVAILABLE"
)

// ServiceError 服务错误类型
// 用于在服务层和API层之间传递结构化错误信息
type ServiceError struct {
	Code          string    `json:"code"`                  // 错误代码（如 NOT_FOUND, VALIDATION_ERROR）
	Message       string    `json:"message"`               // 用户友好的错误消息
	Details       string    `json:"details,omitempty"`     // 详细错误信息（可选）
	Operation     string    `json:"operation,omitempty"`   // 操作名称
	UserID        uint      `json:"user_id,omitempty"`     // 相关用户ID
	ResourceID    uint      `json:"resource_id,omitempty"` // 相关资源ID
	Timestamp     time.Time `json:"timestamp"`             // 错误发生时间
	StackTrace    string    `json:"-"`                     // 堆栈信息（不返回给客户端）
	OriginalError error     `json:"-"`                     // 原始错误（不返回给客户端）
}

// Error 实现 error 接口
func (e *ServiceError) Error() string {
	if e.Details != "" {
		return fmt.Sprintf("%s: %s", e.Message, e.Details)
	}
	return e.Message
}

// Unwrap 支持 errors.Unwrap，用于错误链追踪
func (e *ServiceError) Unwrap() error {
	return e.OriginalError
}

// WithContext 添加上下文信息到错误
// 返回错误自身以支持链式调用
func (e *ServiceError) WithContext(operation string, userID, resourceID uint) *ServiceError {
	e.Operation = operation
	e.UserID = userID
	e.ResourceID = resourceID
	return e
}

// LogError 记录错误详情到日志系统
func (e *ServiceError) LogError() {
	fields := []zap.Field{
		zap.String("error_code", e.Code),
		zap.String("error_message", e.Message),
		zap.Time("timestamp", e.Timestamp),
	}

	if e.Operation != "" {
		fields = append(fields, zap.String("operation", e.Operation))
	}
	if e.UserID > 0 {
		fields = append(fields, zap.Uint("user_id", e.UserID))
	}
	if e.ResourceID > 0 {
		fields = append(fields, zap.Uint("resource_id", e.ResourceID))
	}
	if e.Details != "" {
		fields = append(fields, zap.String("details", e.Details))
	}
	if e.OriginalError != nil {
		fields = append(fields, zap.String("original_error", e.OriginalError.Error()))
	}
	if e.StackTrace != "" {
		fields = append(fields, zap.String("stack_trace", e.StackTrace))
	}

	logger.Error("Service error occurred", fields...)
}

// 用于创建常见错误的辅助函数

// NewNotFoundError 创建资源不存在错误
func NewNotFoundError(message string) *ServiceError {
	return newServiceError(ErrCodeNotFound, message, nil)
}

// NewUnauthorizedError 创建未授权错误
func NewUnauthorizedError(message string) *ServiceError {
	return newServiceError(ErrCodeUnauthorized, message, nil)
}

// NewForbiddenError 创建禁止访问错误
func NewForbiddenError(message string) *ServiceError {
	return newServiceError(ErrCodeForbidden, message, nil)
}

// NewValidationError 创建参数验证错误
func NewValidationError(message string) *ServiceError {
	return newServiceError(ErrCodeValidation, message, nil)
}

// NewDuplicateError 创建资源重复错误
func NewDuplicateError(message string) *ServiceError {
	return newServiceError(ErrCodeDuplicate, message, nil)
}

// NewInternalError 创建内部服务错误
func NewInternalError(message string) *ServiceError {
	return newServiceError(ErrCodeInternal, message, nil)
}

// NewServiceError 创建服务错误（内部使用）
func NewServiceError(code, message string, originalError error) *ServiceError {
	return newServiceError(code, message, originalError)
}

// newServiceError 内部函数，创建带完整上下文的服务错误
func newServiceError(code, message string, originalError error) *ServiceError {
	// 获取调用栈信息
	_, file, line, _ := runtime.Caller(2)
	stackTrace := fmt.Sprintf("%s:%d", file, line)

	err := &ServiceError{
		Code:          code,
		Message:       message,
		Timestamp:     time.Now(),
		StackTrace:    stackTrace,
		OriginalError: originalError,
	}

	// 如果有原始错误，将其作为详情
	if originalError != nil {
		err.Details = originalError.Error()
	}

	return err
}

// WrapError 包装 错误为服务错误
func WrapError(err error, code, message string) *ServiceError {
	if err == nil {
		return nil
	}
	return newServiceError(code, message, err)
}

// WrapInternalError 将 错误包装为内部服务错误
func WrapInternalError(err error, message string) *ServiceError {
	return WrapError(err, ErrCodeInternal, message)
}

// NewInternalErrorWithDetails 创建带原始错误详情的内部错误
func NewInternalErrorWithDetails(message string, err error) *ServiceError {
	return newServiceError(ErrCodeInternal, message, err)
}

// NewNotFoundErrorWithDetails 创建带详细描述的资源不存在错误
func NewNotFoundErrorWithDetails(message string, details string) *ServiceError {
	err := newServiceError(ErrCodeNotFound, message, nil)
	err.Details = details
	return err
}

// NewValidationErrorWithDetails 创建带详细描述的参数验证错误
func NewValidationErrorWithDetails(message string, details string) *ServiceError {
	err := newServiceError(ErrCodeValidation, message, nil)
	err.Details = details
	return err
}

// AsServiceError 尝试从错误链中提取 ServiceError
func AsServiceError(err error) (*ServiceError, bool) {
	if err == nil {
		return nil, false
	}
	var serviceErr *ServiceError
	if errors.As(err, &serviceErr) {
		return serviceErr, true
	}
	return nil, false
}

// IsCode 判断错误是否为指定错误码
func IsCode(err error, code string) bool {
	serviceErr, ok := AsServiceError(err)
	if !ok {
		return false
	}
	return serviceErr.Code == code
}

// IsNotFound 判断错误是否为 NotFound
func IsNotFound(err error) bool {
	return IsCode(err, ErrCodeNotFound)
}
