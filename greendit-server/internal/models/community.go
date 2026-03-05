// Package models 包含子论坛相关的数据模型定义
// 子论坛模型用于实现Reddit风格的Community功能，每个子论坛是一个独立的讨论Community
package models

import (
	"time" // 时间处理包

	"gorm.io/gorm" // GORM ORM库
)

// Community 子论坛数据模型结构体
// 该结构体定义了子论坛（类似Reddit的subreddit）的所有属性
// 每个子论坛是一个独立的Community，User可以在其中发布Post和讨论
type Community struct {
	// 基础标识字段
	ID          uint   `json:"id" gorm:"primaryKey"`                              // 子论坛唯一标识符（主键，自增）
	Name        string `json:"name" gorm:"uniqueIndex;not null;type:varchar(50)"` // 子论坛名称（唯一索引，URL标识符，最大50字符）
	Title       string `json:"title" gorm:"not null;type:varchar(100)"`           // 子论坛标题（显示名称，最大100字符）
	Description string `json:"description" gorm:"type:text"`                      // 子论坛描述（可选，介绍社区主题和规则）

	// 外观定制字段
	Icon   string `json:"icon" gorm:"type:varchar(500)"`   // 子论坛图标URL（可选，显示在标题旁，最大500字符）
	Banner string `json:"banner" gorm:"type:varchar(500)"` // 子论坛横幅图片URL（可选，顶部装饰图，最大500字符）

	// 管理和分类字段
	Category   string `json:"category" gorm:"type:varchar(50);index"`           // 社区分类（如"技术"、"娱乐"等，有索引）
	Language   string `json:"language" gorm:"default:'zh-CN';type:varchar(10)"` // 社区主要语言
	Rules      string `json:"rules" gorm:"type:text"`                           // 社区规则（管理员设置）
	Guidelines string `json:"guidelines" gorm:"type:text"`                      // 发帖指导原则

	// 统计字段
	Subscribers int `json:"subscribers" gorm:"default:0;index"` // 订阅者数量（统计订阅该社区的用户数，有索引用于排行）
	PostCount   int `json:"post_count" gorm:"default:0"`        // 帖子数量缓存

	// 运行时字段（不存储在数据库中，通过 community_subscriptions 表查询填充）
	IsSubscribed bool `json:"is_subscribed" gorm:"-"` // 当前用户是否已订阅该社区（瞬态字段，API响应时填充）

	// 权限和状态字段
	IsPrivate       bool `json:"is_private" gorm:"default:false;index"` // 是否私有（false=公开，true=仅成员可见，有索引）
	IsArchived      bool `json:"is_archived" gorm:"default:false"`      // 是否已归档（归档后不能发新帖）
	RequireApproval bool `json:"require_approval" gorm:"default:false"` // 新帖是否需要审批

	// 管理员字段
	OwnerID uint `json:"owner_id" gorm:"not null;index"` // 创建者ID（外键，指向users表，有索引）

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at" gorm:"index"` // 子论坛创庺时间（自动设置，有索引用于时间排序）
	UpdatedAt time.Time      `json:"updated_at"`              // 子论坛最后修改时间（自动更新）
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`          // 软删除时间戳（删除时设置，不在JSON中返回）

	// 关联关系（数据库外键关联）
	User       *User                 `json:"user,omitempty" gorm:"foreignKey:OwnerID" swaggerignore:"true"`      // 社区创建者（多对一关联）
	Posts      []*Post               `json:"posts,omitempty" gorm:"foreignKey:CommunityID" swaggerignore:"true"` // 该子论坛下的所有帖子（一对多关联）
	Moderators []*CommunityModerator `json:"moderators,omitempty" gorm:"foreignKey:CommunityID"`                 // 社区管理员关系（一对多关联）
}

// =============================================================================
// Community管理员模型
// =============================================================================

// CommunityModerator 社区管理员关系模型
// 定义Community与管理员之间的多对多关系
type CommunityModerator struct {
	ID          uint   `json:"id" gorm:"primaryKey"`                                          // 主键ID
	CommunityID uint   `json:"community_id" gorm:"not null;uniqueIndex:idx_unique_moderator"` // 社区ID（外键）
	UserID      uint   `json:"user_id" gorm:"not null;uniqueIndex:idx_unique_moderator"`      // 用户ID（外键）
	Role        string `json:"role" gorm:"type:varchar(20);default:'moderator'"`              // 管理员角色（moderator/admin）

	// 权限字段
	CanDeletePosts    bool `json:"can_delete_posts" gorm:"default:true"`    // 能否删除帖子
	CanDeleteComments bool `json:"can_delete_comments" gorm:"default:true"` // 能否删除评论
	CanBanUsers       bool `json:"can_ban_users" gorm:"default:false"`      // 能否封禁用户
	CanEditSettings   bool `json:"can_edit_settings" gorm:"default:false"`  // 能否编辑社区设置

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at"`     // 任命时间
	UpdatedAt time.Time      `json:"updated_at"`     // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // 软删除时间

	// 关联关系
	Community *Community `json:"community,omitempty" gorm:"foreignKey:CommunityID"` // 关联社区
	User      *User      `json:"user,omitempty" gorm:"foreignKey:UserID"`           // 关联用户
}

// TableName 设置表名
func (CommunityModerator) TableName() string {
	return "community_moderators"
}

// IsAdmin 检查是否为管理员
func (cm *CommunityModerator) IsAdmin() bool {
	return cm.Role == "admin"
}

// HasFullPermission 检查是否拥有全部权限
func (cm *CommunityModerator) HasFullPermission() bool {
	return cm.CanDeletePosts && cm.CanDeleteComments && cm.CanBanUsers && cm.CanEditSettings
}

// =============================================================================
// Community订阅模型
// =============================================================================

// CommunitySubscription 社区订阅关系模型结构体
// 代表User与Community之间的订阅关系，采用规范化的关系管理
type CommunitySubscription struct {
	// 基本字段
	ID uint `json:"id" gorm:"primaryKey"` // 订阅关系唯一标识ID（主键）

	// 关系字段
	UserID      uint `json:"user_id" gorm:"not null;uniqueIndex:idx_unique_subscription"`      // 订阅者ID（外键）
	CommunityID uint `json:"community_id" gorm:"not null;uniqueIndex:idx_unique_subscription"` // 被订阅社区ID（外键）

	// 订阅设置
	NotificationEnabled bool       `json:"notification_enabled" gorm:"default:true"` // 是否启用通知
	MuteUntil           *time.Time `json:"mute_until,omitempty"`                     // 静音到期时间（可选）

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at"`     // 订阅时间
	UpdatedAt time.Time      `json:"updated_at"`     // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // 软删除时间（JSON忽略，有索引）

	// 关联关系
	User      *User      `json:"user,omitempty" gorm:"foreignKey:UserID"`           // 订阅用户信息
	Community *Community `json:"community,omitempty" gorm:"foreignKey:CommunityID"` // 被订阅社区信息
}

// TableName 设置表名
func (CommunitySubscription) TableName() string {
	return "community_subscriptions"
}

// CommunitySubscriptionStats 社区订阅统计结构体
// 用于返回订阅相关的统计数据
type CommunitySubscriptionStats struct {
	UserID            uint  `json:"user_id"`            // 用户ID
	SubscribedCount   int64 `json:"subscribed_count"`   // 用户订阅的社区数量
	CommunityID       uint  `json:"community_id"`       // 社区ID
	SubscribersCount  int64 `json:"subscribers_count"`  // 社区订阅者数量
	ActiveSubscribers int64 `json:"active_subscribers"` // 活跃订阅者数量（启用通知的）
}

// IsNotificationActive 检查通知是否激活
func (cs *CommunitySubscription) IsNotificationActive() bool {
	if !cs.NotificationEnabled {
		return false
	}

	// 检查是否在静音期间
	if cs.MuteUntil != nil && cs.MuteUntil.After(time.Now()) {
		return false
	}

	return true
}
