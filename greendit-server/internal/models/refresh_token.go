// Package models 提供数据模型定义
package models

import (
	"time"

	"gorm.io/gorm"
)

// RefreshToken 刷新令牌模型
// 用于存储User的刷新令牌信息，支持令牌撤销和过期管理
type RefreshToken struct {
	ID         uint           `gorm:"primarykey" json:"id"`                                  // 主键ID
	UserID     uint           `gorm:"not null;index" json:"user_id"`                         // 用户ID，外键关联用户表
	TokenHash  string         `gorm:"uniqueIndex;not null;size:512" json:"-"`                // 令牌哈希值，用于安全验证（不返回给客户端）
	ExpiresAt  time.Time      `gorm:"not null;index" json:"expires_at"`                      // 令牌过期时间（添加索引用于清理过期token）
	IsRevoked  bool           `gorm:"default:false;index" json:"is_revoked"`                 // 撤销状态（添加索引用于快速查询）
	UseCount   int            `gorm:"default:0" json:"use_count"`                            // 使用次数
	LastUsedAt *time.Time     `json:"last_used_at,omitempty"`                                // 最后使用时间
	CreatedAt  time.Time      `json:"created_at"`                                            // 创建时间
	UpdatedAt  time.Time      `json:"updated_at"`                                            // 更新时间
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`                     // 软删除时间
	User       User           `gorm:"foreignKey:UserID;references:ID" json:"user,omitempty"` // 关联用户（可选，用于预加载）
}

// TableName 指定表名
func (RefreshToken) TableName() string {
	return "refresh_tokens"
}

// IsExpired 检查令牌是否已过期
func (rt *RefreshToken) IsExpired() bool {
	return time.Now().After(rt.ExpiresAt)
}

// IsValid 检查令牌是否有效（未过期且未撤销）
func (rt *RefreshToken) IsValid() bool {
	return !rt.IsExpired() && !rt.IsRevoked
}

// Revoke 撤销令牌
func (rt *RefreshToken) Revoke() {
	rt.IsRevoked = true
}

// IncrementUseCount 增加使用计数并更新最后使用时间
func (rt *RefreshToken) IncrementUseCount() {
	rt.UseCount++
	now := time.Now()
	rt.LastUsedAt = &now
}
