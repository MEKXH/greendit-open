// Package repository 提供数据访问层的工具函数
// 包含分页游标编码、排序验证、字符串验证等辅助功能
package repository

import (
	"encoding/base64"
	"fmt"
	"time"
	"unicode/utf8"

	json "github.com/bytedance/sonic"
	"gorm.io/gorm"
)

// executeInTransaction 统一的事务执行辅助函数
// 自动处理事务的开始、提交和回滚
func executeInTransaction(db *gorm.DB, fn func(tx *gorm.DB) error) error {
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return newInternalError("提交事务失败", err)
	}

	return nil
}

// PostCursor 帖子分页游标结构体
// 用于基于游标的分页查询，包含排序相关的字段
// - Score: 主要排序字段（用于hot/top排序）
// - CreatedAt: 次要排序字段（用于时间排序）
// - ID: 最终排序字段（用于唯一性保证）
type PostCursor struct {
	Score     int       `json:"s"`
	CreatedAt time.Time `json:"t"`
	ID        uint      `json:"i"`
}

// EncodeCursor 编码游标为Base64字符串
// 用于将分页游标传递给前端
func EncodeCursor(cursor interface{}) string {
	data, err := json.Marshal(cursor)
	if err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(data)
}

// DecodeCursor 解码Base64字符串为游标对象
// 用于解析前端传递的分页游标
func DecodeCursor(cursorStr string, target interface{}) error {
	data, err := base64.StdEncoding.DecodeString(cursorStr)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}

// ValidateOrderBy 验证排序字段是否在允许列表中（白名单机制）
// 防止SQL注入，确保只有合法的排序字段才能使用
// 返回值：有效字段返回原字段名，Invalid字段返回Empty字符串
func ValidateOrderBy(orderBy string, allowedFields map[string]bool) string {
	if allowedFields[orderBy] {
		return orderBy
	}
	return ""
}

// validateStringLength 验证字符串长度是否在指定范围内
func validateStringLength(s string, min, max int, fieldName string) error {
	l := utf8.RuneCountInString(s)
	if l < min {
		return newValidationError(fmt.Sprintf("%s 长度不能少于 %d 个字符", fieldName, min))
	}
	if l > max {
		return newValidationError(fmt.Sprintf("%s 长度不能超过 %d 个字符", fieldName, max))
	}
	return nil
}

// ValidateStringLength 验证字符串长度是否在指定范围内（对外暴露版本）
func ValidateStringLength(s string, min, max int, fieldName string) error {
	return validateStringLength(s, min, max, fieldName)
}
