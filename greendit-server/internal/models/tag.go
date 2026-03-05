// Package models 标签模型定义
package models

import (
	"time"

	"gorm.io/gorm"
)

// Tag 标签模型
// 代表Post或Community的Tag，用于分类和搜索
type Tag struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	Name        string `json:"name" gorm:"uniqueIndex;not null;type:varchar(50)"` // 标签名称（唯一，最大50字符）
	Color       string `json:"color,omitempty" gorm:"type:varchar(7)"`            // 标签颜色（十六进制颜色代码）
	Description string `json:"description,omitempty" gorm:"type:text"`            // 标签描述（可选）
	UsageCount  int    `json:"usage_count" gorm:"default:0;index"`                // 使用次数统计

	// 时间戳
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联关系
	Posts []*Post `json:"posts,omitempty" gorm:"many2many:post_tags;"`
}

// PostTag 帖子标签关联模型
// 多对多关联表，记录Post与Tag的关系
type PostTag struct {
	ID     uint `json:"id" gorm:"primaryKey"`
	PostID uint `json:"post_id" gorm:"not null;index:idx_post_tag_post"`
	TagID  uint `json:"tag_id" gorm:"not null;index:idx_post_tag_tag"`

	// 时间戳
	CreatedAt time.Time `json:"created_at"`

	// 关联关系
	Post *Post `json:"post,omitempty" gorm:"foreignKey:PostID"`
	Tag  *Tag  `json:"tag,omitempty" gorm:"foreignKey:TagID"`
}

// TableName 指定PostTag模型的表名
func (PostTag) TableName() string {
	return "post_tags"
}
