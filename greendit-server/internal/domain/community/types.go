// Package community 定义社区领域模型
package community

import "time"

// UserSummary 社区用户摘要信息
type UserSummary struct {
	ID         uint   // 用户ID
	Username   string // 用户名
	Avatar     string // 头像URL
	Karma      int    // 声誉值
	IsVerified bool   // 是否认证
}

// Community 社区领域视图
type Community struct {
	ID          uint   // 社区ID
	Name        string // 社区名称（唯一标识）
	Title       string // 社区标题（显示名称）
	Description string // 社区描述
	Icon        string // 社区图标
	Banner      string // 社区横幅
	Category    string // 分类
	Language    string // 语言
	Rules       string // 社区规则
	Guidelines  string // 社区指南
	Subscribers int    // 订阅人数
	PostCount   int    // 帖子数量

	IsPrivate       bool // 是否私有社区
	IsArchived      bool // 是否已归档
	RequireApproval bool // 是否需要审批才能加入
	IsSubscribed    bool // 当前用户是否已订阅

	OwnerID uint         // 所有者ID
	Owner   *UserSummary // 所有者信息

	CreatedAt time.Time // 创建时间
	UpdatedAt time.Time // 更新时间
}

// CreateInput 创建社区所需的输入
type CreateInput struct {
	Name        string // 社区名称
	Title       string // 社区标题
	Description string // 社区描述
	Rules       string // 社区规则
	Icon        string // 社区图标
	Banner      string // 社区横幅
	OwnerID     uint   // 所有者ID
	IsPrivate   bool   // 是否私有
}

// SubscriptionStats 社区订阅统计信息
type SubscriptionStats struct {
	CommunityID       uint  // 社区ID
	SubscribersCount  int64 // 订阅者总数
	ActiveSubscribers int64 // 活跃订阅者数量
}
