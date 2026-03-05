// Package dto 包含数据传输对象
// 定义统一的响应格式和数据传输结构
package dto

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"greendit-server/internal/errx"

	"greendit-server/internal/infra/logger"
)

// APIResponse 统一API响应格式
type APIResponse struct {
	Code    int         `json:"code"`            // 响应状态码
	Message string      `json:"message"`         // 响应消息
	Data    interface{} `json:"data,omitempty"`  // 响应数据
	Error   interface{} `json:"error,omitempty"` // 错误信息
}

// Pagination 分页信息
type Pagination struct {
	Page       int   `json:"page"`        // 当前页码
	PageSize   int   `json:"page_size"`   // 每页数量
	Total      int64 `json:"total"`       // 总记录数
	TotalPages int   `json:"total_pages"` // 总页数
	HasNext    bool  `json:"has_next"`    // 是否有下一页
	HasPrev    bool  `json:"has_prev"`    // 是否有上一页
}

// PaginatedResponse 带分页的响应格式
type PaginatedResponse struct {
	Code       int         `json:"code"`
	Message    string      `json:"message"`
	Data       interface{} `json:"data"`
	Pagination *Pagination `json:"pagination,omitempty"`
	Error      interface{} `json:"error,omitempty"`
}

// NewSuccessResponse 创建成功响应
func NewSuccessResponse(data interface{}) *APIResponse {
	return &APIResponse{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
	}
}

// NewSuccessResponseWithMessage 创建带自定义消息的成功响应
func NewSuccessResponseWithMessage(message string, data interface{}) *APIResponse {
	return &APIResponse{
		Code:    http.StatusOK,
		Message: message,
		Data:    data,
	}
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(message string, err interface{}) *APIResponse {
	return &APIResponse{
		Code:    http.StatusBadRequest,
		Message: message,
		Error:   err,
	}
}

// NewErrorResponseWithCode 创建带自定义状态码的错误响应
func NewErrorResponseWithCode(code int, message string, err interface{}) *APIResponse {
	return &APIResponse{
		Code:    code,
		Message: message,
		Error:   err,
	}
}

// NewPaginatedResponse 创建分页响应
func NewPaginatedResponse(data interface{}, page, pageSize int, total int64) *PaginatedResponse {
	totalPages := 0
	hasNext := false
	hasPrev := false

	if pageSize > 0 {
		totalPages = int((total + int64(pageSize) - 1) / int64(pageSize))
		hasNext = int64(page) < int64(totalPages)
		hasPrev = page > 1
	}

	return &PaginatedResponse{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
		Pagination: &Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
			HasNext:    hasNext,
			HasPrev:    hasPrev,
		},
	}
}

// SendResponse 发送统一格式的响应
func SendResponse(c *gin.Context, code int, message string, data interface{}) {
	response := &APIResponse{
		Code:    code,
		Message: message,
		Data:    data,
	}
	c.JSON(code, response)
}

// SendSuccessResponse 发送成功响应
func SendSuccessResponse(c *gin.Context, data interface{}) {
	SendResponse(c, http.StatusOK, "success", data)
}

// SendPaginatedResponse 发送分页响应
func SendPaginatedResponse(c *gin.Context, data interface{}, page, pageSize int, total int64) {
	response := NewPaginatedResponse(data, page, pageSize, total)
	c.JSON(http.StatusOK, response)
}

// SendErrorResponse 发送错误响应
func SendErrorResponse(c *gin.Context, code int, message string, err interface{}) {
	response := &APIResponse{
		Code:    code,
		Message: message,
		Error:   err,
	}
	c.JSON(code, response)
}

// SendServiceErrorResponse 处理服务错误并发送响应
func SendServiceErrorResponse(c *gin.Context, serviceErr error, defaultMessage string) {
	if serviceError, ok := errx.AsServiceError(serviceErr); ok {
		// 记录详细错误日志
		serviceError.LogError()

		// 构造安全的错误响应，只暴露代码和Message，隐藏内部Details
		safeError := map[string]string{
			"code":    serviceError.Code,
			"message": serviceError.Message,
		}

		SendErrorResponse(c, errx.HTTPStatusFromCode(serviceError.Code), serviceError.Message, safeError)
		return
	}

	// 对于非服务错误，记录详细日志但仅返回通用错误Message
	logger.Error("Internal server error",
		zap.Error(serviceErr),
		zap.String("context", defaultMessage),
		zap.String("path", c.Request.URL.Path),
	)

	// 不向客户端暴露原始错误详情
	SendErrorResponse(c, http.StatusInternalServerError, defaultMessage, nil)
}
