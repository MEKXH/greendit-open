// Package dto 社区相关的数据传输对象
package dto

import (
	"greendit-server/internal/models"
	"time"
)

// CreateCommunityRequest 创建社区请求结构体
// 定义创建Community时需要提供的数据和验证Rules
type CreateCommunityRequest struct {
	Name        string `json:"name" binding:"required,min=3,max=50" example:"golang"`                        // 社区名称（必填，3-50字符）
	Description string `json:"description" binding:"required,min=1" example:"A community for Go developers"` // 社区描述（必填，至少1字符）
	Rules       string `json:"rules,omitempty" example:"Please follow community guidelines"`                 // 社区规则（可选）
	Icon        string `json:"icon,omitempty" example:"https://example.com/icon.jpg"`                        // 社区头像URL（可选）
	Banner      string `json:"banner,omitempty" example:"https://example.com/banner.jpg"`                    // 社区横幅URL（可选）
}

// CommunitySummaryDTO 社区摘要DTO
// 用于在Post、评论等场景中显示Community基本信息
type CommunitySummaryDTO struct {
	ID           uint   `json:"id"`                      // 社区ID
	Name         string `json:"name"`                    // 社区名称
	Title        string `json:"title,omitempty"`         // 社区标题
	Description  string `json:"description,omitempty"`   // 社区描述
	Icon         string `json:"icon,omitempty"`          // 社区图标
	Subscribers  int    `json:"subscribers"`             // 订阅人数
	IsPrivate    bool   `json:"is_private"`              // 是否私有
	IsSubscribed *bool  `json:"is_subscribed,omitempty"` // 是否已订阅
}

// CommunityMinimalDTO 社区极简DTO
// 仅包含列表页显示所需的最小字段集合
type CommunityMinimalDTO struct {
	ID   uint   `json:"id"`             // 社区ID
	Name string `json:"name"`           // 社区名称
	Icon string `json:"icon,omitempty"` // 社区图标
}

// ToCommunityMinimalDTO 将Community模型转换为CommunityMinimalDTO
func ToCommunityMinimalDTO(community *models.Community) *CommunityMinimalDTO {
	if community == nil {
		return nil
	}
	return &CommunityMinimalDTO{
		ID:   community.ID,
		Name: community.Name,
		Icon: community.Icon,
	}
}

// ToCommunitySummaryDTO 将Community模型转换为CommunitySummaryDTO
// 用于在Post、评论等场景中显示Community基本信息
func ToCommunitySummaryDTO(community *models.Community) *CommunitySummaryDTO {
	if community == nil {
		return nil
	}

	return &CommunitySummaryDTO{
		ID:          community.ID,
		Name:        community.Name,
		Title:       community.Title,
		Description: community.Description,
		Icon:        community.Icon,
		Subscribers: community.Subscribers,
		IsPrivate:   community.IsPrivate,
	}
}

// CommunityDetailDTO 社区详情DTO
// 包含Community完整信息和创建者摘要信息，保护User隐私
type CommunityDetailDTO struct {
	// 基本字段
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`

	// 外观
	Icon   string `json:"icon,omitempty"`
	Banner string `json:"banner,omitempty"`

	// 管理
	Category   string `json:"category,omitempty"`
	Language   string `json:"language"`
	Rules      string `json:"rules,omitempty"`
	Guidelines string `json:"guidelines,omitempty"`

	// 统计
	Subscribers int `json:"subscribers"`
	PostCount   int `json:"post_count"`

	// 状态标志
	IsPrivate       bool `json:"is_private"`
	IsArchived      bool `json:"is_archived"`
	RequireApproval bool `json:"require_approval"`

	// 订阅状态（运行时填充）
	IsSubscribed bool `json:"is_subscribed,omitempty"`

	// 创建者信息（摘要）
	OwnerID uint            `json:"owner_id"`
	User    *UserSummaryDTO `json:"user,omitempty"`

	// 时间戳
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToCommunityDetailDTO 将Community模型转换为CommunityDetailDTO
// 保护User隐私，只返回必要的创建者信息
func ToCommunityDetailDTO(community *models.Community, isSubscribed bool) *CommunityDetailDTO {
	if community == nil {
		return nil
	}

	dto := &CommunityDetailDTO{
		ID:              community.ID,
		Name:            community.Name,
		Title:           community.Title,
		Description:     community.Description,
		Icon:            community.Icon,
		Banner:          community.Banner,
		Category:        community.Category,
		Language:        community.Language,
		Rules:           community.Rules,
		Guidelines:      community.Guidelines,
		Subscribers:     community.Subscribers,
		PostCount:       community.PostCount,
		IsPrivate:       community.IsPrivate,
		IsArchived:      community.IsArchived,
		RequireApproval: community.RequireApproval,
		IsSubscribed:    isSubscribed,
		OwnerID:         community.OwnerID,
		CreatedAt:       community.CreatedAt,
		UpdatedAt:       community.UpdatedAt,
	}

	// 转换创建者信息为摘要
	if community.User != nil {
		dto.User = &UserSummaryDTO{
			ID:         community.User.ID,
			Username:   community.User.Username,
			Avatar:     community.User.Avatar,
			Karma:      community.User.Karma,
			IsVerified: community.User.IsVerified,
		}
	}

	return dto
}

// UpdateCommunityRequest 更新社区请求结构体
// 定义更新Community时可以修改的字段
type UpdateCommunityRequest struct {
	Title       string `json:"title,omitempty" example:"Updated Community Title"`             // 社区显示标题（可选）
	Description string `json:"description,omitempty" example:"Updated community description"` // 社区描述（可选）
	Rules       string `json:"rules,omitempty" example:"Updated community rules"`             // 社区规则（可选）
	Icon        string `json:"icon,omitempty" example:"https://example.com/icon.jpg"`         // 社区图标URL（可选）
	Banner      string `json:"banner,omitempty" example:"https://example.com/banner.jpg"`     // 社区横幅URL（可选）
}

// CommunitySubscriptionResponse 社区订阅状态响应结构体
// 用于返回Community的订阅状态
type CommunitySubscriptionResponse struct {
	CommunityName string `json:"community_name" example:"golang"` // 社区名称
	IsSubscribed  bool   `json:"is_subscribed" example:"true"`    // 是否已订阅
}

// SubscribeCommunityRequest 订阅社区请求结构体
// 定义订阅Community时的可选设置
type SubscribeCommunityRequest struct {
	NotificationEnabled *bool `json:"notification_enabled,omitempty" example:"true"` // 是否启用通知，默认为true（可选）
}

// UpdateSubscriptionSettingsRequest 更新订阅设置请求结构体
// 定义更新Community订阅设置时可以修改的字段
type UpdateSubscriptionSettingsRequest struct {
	NotificationEnabled *bool   `json:"notification_enabled,omitempty" example:"true"`       // 是否启用通知（可选）
	MuteUntil           *string `json:"mute_until,omitempty" example:"2024-12-31T23:59:59Z"` // 静音到期时间（RFC3339格式，可选）
}

// SubscriptionStatsResponse 订阅统计响应结构体
// 用于返回Community的订阅统计信息
type SubscriptionStatsResponse struct {
	TotalSubscribers  int `json:"total_subscribers" example:"1500"`  // 总订阅人数
	ActiveSubscribers int `json:"active_subscribers" example:"1200"` // 活跃订阅者数（近期有活动）
}
