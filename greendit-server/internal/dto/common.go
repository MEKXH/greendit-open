// Package dto 数据传输对象定义
package dto

import "greendit-server/internal/errx"

// PaginatedQueryResult 分页查询结果
// 泛型结构，用于包装任何类型的分页数据
type PaginatedQueryResult[T any] struct {
	Data       []T    `json:"data"`        // 数据列表
	Total      int64  `json:"total"`       // 总记录数
	NextCursor string `json:"next_cursor"` // 下一页游标
}

// PaginatedListResult 列表分页结果 (纯游标)
// 适用于无需 Total Count 的无限滚动场景
type PaginatedListResult[T any] struct {
	Data       []T    `json:"data"`                  // 数据列表
	NextCursor string `json:"next_cursor,omitempty"` // 下一页游标 (空字符串表示没有更多数据)
	HasMore    bool   `json:"has_more"`              // 是否有更多数据
}

// 常见的服务错误代码，从 errx 包重新导出，方便 API 层直接引用
const (
	// ErrCodeNotFound 资源不存在
	ErrCodeNotFound = errx.ErrCodeNotFound
	// ErrCodeUnauthorized 未授权访问
	ErrCodeUnauthorized = errx.ErrCodeUnauthorized
	// ErrCodeForbidden 禁止访问
	ErrCodeForbidden = errx.ErrCodeForbidden
	// ErrCodeValidation 参数验证失败
	ErrCodeValidation = errx.ErrCodeValidation
	// ErrCodeDuplicate 资源重复
	ErrCodeDuplicate = errx.ErrCodeDuplicate
	// ErrCodeInternal 内部服务错误
	ErrCodeInternal = errx.ErrCodeInternal
	// ErrCodeTimeout 请求超时
	ErrCodeTimeout = errx.ErrCodeTimeout
	// ErrCodeRateLimit 请求频率超限
	ErrCodeRateLimit = errx.ErrCodeRateLimit
	// ErrCodeUnavailable 服务不可用
	ErrCodeUnavailable = errx.ErrCodeUnavailable
)

// ServiceError 服务错误类型别名（用于 API 层兼容）
type ServiceError = errx.ServiceError
