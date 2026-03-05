// Package models 用户关注关系模型定义
package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

// Follow 用户关注关系模型结构体
// 代表User之间的关注关系，采用多对多关系实现
type Follow struct {
	// 基本字段
	ID uint `json:"id" gorm:"primaryKey"` // 关系唯一标识ID（主键）

	// 关系字段
	FollowerID  uint `json:"follower_id" gorm:"not null;uniqueIndex:idx_follow_pair"`  // 关注者ID（外键）
	FollowingID uint `json:"following_id" gorm:"not null;uniqueIndex:idx_follow_pair"` // 被关注者ID（外键）

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at"`     // 关注时间
	UpdatedAt time.Time      `json:"updated_at"`     // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // 软删除时间（JSON忽略，有索引）

	// 关联关系
	Follower  *User `json:"follower,omitempty" gorm:"foreignKey:FollowerID"`   // 关注者信息
	Following *User `json:"following,omitempty" gorm:"foreignKey:FollowingID"` // 被关注者信息
}

// TableName 设置表名
func (Follow) TableName() string {
	return "follows"
}

// BeforeCreate GORM钩子，在创建前验证数据
func (f *Follow) BeforeCreate(tx *gorm.DB) error {
	// 防止自我关注
	if f.FollowerID == f.FollowingID {
		return errors.New("不能关注自己")
	}
	return nil
}

// BeforeUpdate GORM钩子，在更新前验证数据
func (f *Follow) BeforeUpdate(tx *gorm.DB) error {
	// 防止自我关注
	if f.FollowerID == f.FollowingID {
		return errors.New("不能关注自己")
	}
	return nil
}

// FollowCountStats 关注统计结构体
// 用于返回关注相关的统计数据
type FollowCountStats struct {
	UserID         uint `json:"user_id"`         // 用户ID
	FollowersCount int  `json:"followers_count"` // 粉丝数量
	FollowingCount int  `json:"following_count"` // 关注数量
}
