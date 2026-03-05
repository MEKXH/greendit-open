// Package handlers 提供所有HTTP请求处理器的实现
// 本文件包含各处理器共享的公共工具函数，如认证校验、参数解析、分页处理等
package handlers

import (
	"fmt"
	"math"
	"strconv"

	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin"
)

// GetUserIDFromContext 从Gin上下文中获取用户ID
func GetUserIDFromContext(c *gin.Context) (uint, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}

	switch v := userID.(type) {
	case uint:
		return v, true
	case uint8:
		return uint(v), true
	case uint16:
		return uint(v), true
	case uint32:
		return uint(v), true
	case uint64:
		if v > uint64(^uint(0)) {
			return 0, false
		}
		return uint(v), true
	case int:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int8:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int16:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int32:
		if v < 0 {
			return 0, false
		}
		return uint(v), true
	case int64:
		if v < 0 || uint64(v) > uint64(^uint(0)) {
			return 0, false
		}
		return uint(v), true
	case float64:
		if v < 0 || v > float64(^uint(0)) || math.Trunc(v) != v {
			return 0, false
		}
		return uint(v), true
	case string:
		parsed, err := strconv.ParseUint(v, 10, 64)
		if err != nil || parsed > uint64(^uint(0)) {
			return 0, false
		}
		return uint(parsed), true
	default:
		return 0, false
	}
}

// RequireAuth 需要认证的处理函数辅助器
func RequireAuth(c *gin.Context) (uint, bool) {
	userID, ok := GetUserIDFromContext(c)
	if !ok {
		dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("用户未认证"), "用户未认证")
		return 0, false
	}
	return userID, true
}

// ValidateIDParam 验证URL参数中的ID，并将其设置到上下文中
func ValidateIDParam(c *gin.Context, paramName string) (uint, bool) {
	idStr := c.Param(paramName)
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError(fmt.Sprintf("Invalid %s", paramName)), fmt.Sprintf("Invalid %s", paramName))
		return 0, false
	}
	return uint(id), true
}

// PaginationParams 分页参数结构体
type PaginationParams struct {
	Page   int `json:"page"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

// GetPaginationParams 从请求中提取分页参数
func GetPaginationParams(c *gin.Context) PaginationParams {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	// 校验并规范化分页参数
	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	} else if limit > 100 {
		limit = 100 // Cap limit at 100 to prevent DoS
	}

	offset := (page - 1) * limit

	return PaginationParams{
		Page:   page,
		Limit:  limit,
		Offset: offset,
	}
}

// BindJSONRequest 绑定JSON请求并处理错误
func BindJSONRequest(c *gin.Context, req interface{}) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		HandleValidationErrorWithDetails(c, "请求参数格式错误", err.Error())
		return false
	}
	return true
}

// UpdateMapEntry 更新映射条目
type UpdateMapEntry struct {
	Key   string
	Value interface{}
}

// CreateUpdateMapFromEntries 从条目列表创建更新映射
func CreateUpdateMapFromEntries(entries ...UpdateMapEntry) map[string]interface{} {
	updateMap := make(map[string]interface{})
	for _, entry := range entries {
		switch v := entry.Value.(type) {
		case string:
			if v != "" {
				updateMap[entry.Key] = v
			}
		case *string:
			if v != nil && *v != "" {
				updateMap[entry.Key] = *v
			}
		case int, int64, uint, uint64:
			updateMap[entry.Key] = v
		default:
			if v != nil {
				updateMap[entry.Key] = v
			}
		}
	}
	return updateMap
}

// GetUploadFileFromContext 从上下文获取上传文件信息
func GetUploadFileFromContext(c *gin.Context) (interface{}, interface{}, bool) {
	file, exists := c.Get("upload_file")
	if !exists {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("文件信息丢失"), "文件信息丢失")
		return nil, nil, false
	}

	header, exists := c.Get("upload_header")
	if !exists {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("文件头信息丢失"), "文件头信息丢失")
		return nil, nil, false
	}

	return file, header, true
}

// GetFileCategoryFromContext 从上下文获取文件类别信息（用于通用文件上传）
func GetFileCategoryFromContext(c *gin.Context) (string, bool) {
	fileCategory, exists := c.Get("file_category")
	if !exists {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("文件类别信息丢失"), "文件类别信息丢失")
		return "", false
	}

	category, ok := fileCategory.(string)
	if !ok {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("文件类别格式错误"), "文件类别格式错误")
		return "", false
	}

	return category, true
}

// HandleValidationErrorWithDetails 处理带详细信息的验证错误
func HandleValidationErrorWithDetails(c *gin.Context, message string, details string) {
	dto.SendServiceErrorResponse(c, errx.NewValidationErrorWithDetails(message, details), message)
}
