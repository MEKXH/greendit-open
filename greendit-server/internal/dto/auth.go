// Package dto 认证相关的数据传输对象
package dto

import (
	domainuser "greendit-server/internal/domain/user"
	"time"
)

// RegisterRequest 用户注册请求结构体
// 定义User注册时需要提供的数据和验证Rules
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=20" example:"john_doe"`       // 用户名（必填，3-20字符）
	Email    string `json:"email" binding:"required,email,max=255" example:"john@example.com"` // 邮箱（必填，需要有效邮箱格式，最大255字符）
	Password string `json:"password" binding:"required,min=6,max=100" example:"SecurePass123"` // 密码（必填，至少6位字符，最大100字符）

	// 可选个人信息字段
	Age        *int    `json:"age,omitempty" example:"25"`                                                      // 年龄（可选）
	Gender     string  `json:"gender,omitempty" example:"男" binding:"omitempty,max=10"`                         // 性别（可选，最大10字符）
	Address    string  `json:"address,omitempty" example:"北京市朝阳区" binding:"omitempty,max=200"`                  // 地址（可选，最大200字符）
	Birthday   *string `json:"birthday,omitempty" example:"1999-01-01"`                                         // 生日（可选，格式：YYYY-MM-DD）
	Website    string  `json:"website,omitempty" example:"https://example.com" binding:"omitempty,url,max=200"` // 个人网站（可选，最大200字符）
	Occupation string  `json:"occupation,omitempty" example:"软件工程师" binding:"omitempty,max=100"`                // 职业（可选，最大100字符）
	Interests  string  `json:"interests,omitempty" example:"编程,音乐,旅行" binding:"omitempty,max=500"`              // 兴趣爱好（可选，最大500字符）
}

// LoginRequest 用户登录请求结构体
// 定义User登录时需要提供的数据
type LoginRequest struct {
	Username string `json:"username" binding:"required,max=255" example:"john_doe"`      // 用户名或邮箱（必填，最大255字符）
	Password string `json:"password" binding:"required,max=100" example:"SecurePass123"` // 密码（必填，最大100字符）
}

// RefreshTokenRequest 刷新token请求结构体
// 定义刷新token时需要提供的数据
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required" example:"eyJhbGciOiJIUzI1NiIs..."` // 刷新令牌（必填）
}

// AuthResponse 认证响应结构体
// 用于注册和登录成功后返回的数据
type AuthResponse struct {
	AccessToken  string  `json:"access_token" example:"eyJhbGciOiJIUzI1NiIs..."`  // 访问令牌
	RefreshToken string  `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIs..."` // 刷新令牌
	User         UserDTO `json:"user"`                                            // 用户信息（不包含密码等敏感信息）
}

// RefreshTokenResponse 刷新token响应结构体
// 定义刷新token成功后返回给客户端的数据格式
type RefreshTokenResponse struct {
	AccessToken  string `json:"access_token" example:"eyJhbGciOiJIUzI1NiIs..."`  // 新的访问令牌
	RefreshToken string `json:"refresh_token" example:"eyJhbGciOiJIUzI1NiIs..."` // 新的刷新令牌
}

// UserDTO 用户数据传输对象
// 用于在API响应中返回User信息（根据隐私设置过滤敏感字段）
type UserDTO struct {
	ID           uint       `json:"id" example:"1"`                                      // 用户ID
	Username     string     `json:"username" example:"john_doe"`                         // 用户名
	Email        string     `json:"email,omitempty" example:"john@example.com"`          // 邮箱（可选，取决于隐私设置）
	Avatar       string     `json:"avatar,omitempty" example:"https://...avatar.jpg"`    // 头像URL（可选）
	Bio          string     `json:"bio,omitempty" example:"Software developer"`          // 个人简介（可选，取决于隐私设置）
	Karma        int        `json:"karma" example:"150"`                                 // 用户声誉积分
	OnlineStatus bool       `json:"online_status,omitempty" example:"true"`              // 用户在线状态（可选，取决于隐私设置）
	CreatedAt    *time.Time `json:"created_at,omitempty" example:"2024-01-01T00:00:00Z"` // 用户账号创建时间（可选，取决于隐私设置）

	// 个人信息字段（根据隐私设置过滤）
	Age        *int       `json:"age,omitempty" example:"25"`                        // 年龄（可选，取决于隐私设置）
	Gender     string     `json:"gender,omitempty" example:"男"`                      // 性别（可选，取决于隐私设置）
	Address    string     `json:"address,omitempty" example:"北京市朝阳区"`                // 地址（可选，取决于隐私设置）
	Birthday   *time.Time `json:"birthday,omitempty" example:"1999-01-01T00:00:00Z"` // 生日（可选，取决于隐私设置）
	Website    string     `json:"website,omitempty" example:"https://example.com"`   // 个人网站（可选，取决于隐私设置）
	Occupation string     `json:"occupation,omitempty" example:"软件工程师"`              // 职业（可选，取决于隐私设置）
	Interests  string     `json:"interests,omitempty" example:"编程,音乐,旅行"`            // 兴趣爱好（可选，取决于隐私设置）

	// 隐私设置（仅当查看者是User本人时返回）
	PrivacySettings *domainuser.PrivacySettings `json:"privacy_settings,omitempty"` // 隐私设置（仅本人可见）

	// 统计信息
	FollowersCount int `json:"followers_count" example:"100"` // 粉丝数量
	FollowingCount int `json:"following_count" example:"50"`  // 关注数量
}
