// Package dto 用户相关的数据传输对象
package dto

import (
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/models"
)

// UserSummaryDTO 用户摘要DTO
// 只包含基本的公开信息，保护User隐私
// 用于在Post、评论、Community等场景中显示User信息
type UserSummaryDTO struct {
	ID         uint   `json:"id"`
	Username   string `json:"username"`
	Avatar     string `json:"avatar,omitempty"`
	Karma      int    `json:"karma"`
	IsVerified bool   `json:"is_verified"`
	IsBot      bool   `json:"is_bot"`
}

// UserMinimalDTO 用户极简DTO
// 仅包含列表页显示所需的最小字段集合
// 用于Post列表、评论列表等高频场景
type UserMinimalDTO struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Avatar   string `json:"avatar,omitempty"`
}

// ToUserMinimalDTO 将User模型转换为UserMinimalDTO
func ToUserMinimalDTO(user *models.User) *UserMinimalDTO {
	if user == nil {
		return nil
	}
	return &UserMinimalDTO{
		ID:       user.ID,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

// ToUserSummaryDTO 将User模型转换为UserSummaryDTO
// 保护User隐私，只返回必要的公开信息
func ToUserSummaryDTO(user *models.User) *UserSummaryDTO {
	if user == nil {
		return nil
	}

	return &UserSummaryDTO{
		ID:         user.ID,
		Username:   user.Username,
		Avatar:     user.Avatar,
		Karma:      user.Karma,
		IsVerified: user.IsVerified,
	}
}

// ToUserSummaryDTOFromDomain 将领域用户摘要转换为UserSummaryDTO
func ToUserSummaryDTOFromDomain(user domainuser.Summary) UserSummaryDTO {
	return UserSummaryDTO{
		ID:         user.ID,
		Username:   user.Username,
		Avatar:     user.Avatar,
		Karma:      user.Karma,
		IsVerified: user.IsVerified,
	}
}

// ToUserSummaryDTOsFromDomain 批量转换领域用户摘要
func ToUserSummaryDTOsFromDomain(users []domainuser.Summary) []UserSummaryDTO {
	if len(users) == 0 {
		return []UserSummaryDTO{}
	}
	result := make([]UserSummaryDTO, len(users))
	for i, user := range users {
		result[i] = ToUserSummaryDTOFromDomain(user)
	}
	return result
}

// UpdateProfileRequest 更新用户资料请求结构体
// 定义User更新个人资料时可以修改的字段
type UpdateProfileRequest struct {
	Avatar string `json:"avatar" example:"https://example.com/avatar.jpg"` // 头像URL（可选）
	Bio    string `json:"bio" example:"Software developer at XYZ"`         // 个人简介（可选）

	// 可选个人信息字段
	Age        *int    `json:"age,omitempty" example:"25"`                                                      // 年龄（可选）
	Gender     string  `json:"gender,omitempty" example:"男" binding:"omitempty,max=50"`                         // 性别（可选，最大50字符）
	Address    string  `json:"address,omitempty" example:"北京市朝阳区" binding:"omitempty,max=200"`                  // 地址（可选，最大200字符）
	Birthday   *string `json:"birthday,omitempty" example:"1999-01-01"`                                         // 生日（可选，格式：YYYY-MM-DD）
	Website    string  `json:"website,omitempty" example:"https://example.com" binding:"omitempty,url,max=200"` // 个人网站（可选，最大200字符）
	Occupation string  `json:"occupation,omitempty" example:"软件工程师" binding:"omitempty,max=100"`                // 职业（可选，最大100字符）
	Interests  string  `json:"interests,omitempty" example:"编程,音乐,旅行" binding:"omitempty,max=500"`              // 兴趣爱好（可选，最大500字符）
}

// PostSavedResponse 帖子收藏状态响应结构体
// 用于返回Post的收藏状态
type PostSavedResponse struct {
	PostID  uint `json:"post_id" example:"123"`   // 帖子ID
	IsSaved bool `json:"is_saved" example:"true"` // 是否已收藏
}

// UpdatePrivacySettingsRequest 更新隐私设置请求结构体
// 定义User更新隐私设置时可以修改的字段（使用指针类型支持可选字段）
type UpdatePrivacySettingsRequest struct {
	// 个人信息可见性设置
	IsProfilePublic  *bool `json:"is_profile_public,omitempty" example:"true"`  // 个人资料是否公开
	ShowBio          *bool `json:"show_bio,omitempty" example:"true"`           // 是否显示个人简介
	ShowOnlineStatus *bool `json:"show_online_status,omitempty" example:"true"` // 是否显示在线状态
	ShowEmail        *bool `json:"show_email,omitempty" example:"false"`        // 是否显示邮箱地址
	ShowCreatedAt    *bool `json:"show_created_at,omitempty" example:"true"`    // 是否显示创建时间

	// 个人详细信息可见性设置
	ShowAge        *bool `json:"show_age,omitempty" example:"true"`        // 是否显示年龄
	ShowGender     *bool `json:"show_gender,omitempty" example:"true"`     // 是否显示性别
	ShowAddress    *bool `json:"show_address,omitempty" example:"false"`   // 是否显示地址
	ShowBirthday   *bool `json:"show_birthday,omitempty" example:"true"`   // 是否显示生日
	ShowWebsite    *bool `json:"show_website,omitempty" example:"true"`    // 是否显示个人网站
	ShowOccupation *bool `json:"show_occupation,omitempty" example:"true"` // 是否显示职业
	ShowInterests  *bool `json:"show_interests,omitempty" example:"true"`  // 是否显示兴趣爱好

	// Content可见性设置
	IsPostsPublic      *bool `json:"is_posts_public,omitempty" example:"true"`        // 发布的帖子是否公开
	IsCommentsPublic   *bool `json:"is_comments_public,omitempty" example:"true"`     // 发表的评论是否公开
	IsSavedPostsPublic *bool `json:"is_saved_posts_public,omitempty" example:"false"` // 收藏的帖子是否公开

	// 交互和历史设置
	IsVoteHistoryPublic  *bool `json:"is_vote_history_public,omitempty" example:"false"` // 投票历史是否公开
	AllowPrivateMessages *bool `json:"allow_private_messages,omitempty" example:"true"`  // 是否允许私信
}

// FollowResponse 关注响应结构体
// 用于返回关注操作的结果
type FollowResponse struct {
	IsFollowing bool   `json:"is_following" example:"true"` // 是否正在关注
	Username    string `json:"username" example:"john_doe"` // 被关注的用户名
}

// FollowStatsResponse 关注统计响应结构体
// 用于返回User的关注统计信息
type FollowStatsResponse struct {
	FollowersCount int `json:"followers_count" example:"150"` // 粉丝数
	FollowingCount int `json:"following_count" example:"80"`  // 关注数
}
