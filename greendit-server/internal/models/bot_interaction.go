// Package models Bot交互记录模型
package models

import (
	"time"

	"gorm.io/gorm"
)

// BotInteraction 机器人交互记录
// 用于跟踪和统计机器人的每次交互
type BotInteraction struct {
	ID               uint           `json:"id" gorm:"primaryKey"`
	BotUserID        uint           `json:"bot_user_id" gorm:"not null;index"`                               // Bot 用户 ID
	TriggerUserID    uint           `json:"trigger_user_id" gorm:"not null;index"`                           // 触发用户 ID
	PostID           uint           `json:"post_id" gorm:"not null;index"`                                   // 帖子 ID
	TriggerCommentID uint           `json:"trigger_comment_id" gorm:"not null;index"`                        // 触发评论 ID
	BotReplyID       *uint          `json:"bot_reply_id,omitempty" gorm:"index"`                             // Bot 回复评论 ID
	AIProvider       string         `json:"ai_provider" gorm:"column:ai_provider;type:varchar(50);not null"` // AI 提供商
	AIModel          string         `json:"ai_model" gorm:"column:ai_model;type:varchar(100);not null"`      // AI 模型
	TokensUsed       int            `json:"tokens_used" gorm:"default:0"`                                    // Token 消耗
	ProcessingTimeMs int            `json:"processing_time_ms" gorm:"default:0"`                             // 处理时间(ms)
	Status           string         `json:"status" gorm:"type:varchar(20);default:'pending';index"`          // pending/processing/completed/failed
	ErrorMessage     string         `json:"error_message,omitempty" gorm:"type:text"`                        // 错误信息
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"-" gorm:"index"`
}
