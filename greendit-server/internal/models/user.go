// Package models 用户模型定义
package models

import (
	"time" // 时间处理包

	"golang.org/x/crypto/bcrypt" // 密码哈希加密包
	"gorm.io/gorm"               // GORM ORM库
)

// PrivacySettings 用户隐私设置结构体
type PrivacySettings struct {
	// 个人信息可见性设置
	IsProfilePublic  bool `json:"is_profile_public" gorm:"default:true"`  // 个人资料是否公开
	ShowBio          bool `json:"show_bio" gorm:"default:true"`           // 是否显示个人简介
	ShowOnlineStatus bool `json:"show_online_status" gorm:"default:true"` // 是否显示在线状态
	ShowEmail        bool `json:"show_email" gorm:"default:true"`         // 是否显示邮箱地址
	ShowCreatedAt    bool `json:"show_created_at" gorm:"default:false"`   // 是否显示创建时间

	// 个人详细信息可见性设置
	ShowAge        bool `json:"show_age" gorm:"default:true"`        // 是否显示年龄
	ShowGender     bool `json:"show_gender" gorm:"default:true"`     // 是否显示性别
	ShowAddress    bool `json:"show_address" gorm:"default:false"`   // 是否显示地址
	ShowBirthday   bool `json:"show_birthday" gorm:"default:true"`   // 是否显示生日
	ShowWebsite    bool `json:"show_website" gorm:"default:true"`    // 是否显示个人网站
	ShowOccupation bool `json:"show_occupation" gorm:"default:true"` // 是否显示职业
	ShowInterests  bool `json:"show_interests" gorm:"default:true"`  // 是否显示兴趣爱好

	// Content可见性设置
	IsPostsPublic      bool `json:"is_posts_public" gorm:"default:true"`       // 发布的帖子是否公开
	IsCommentsPublic   bool `json:"is_comments_public" gorm:"default:true"`    // 发表的评论是否公开
	IsSavedPostsPublic bool `json:"is_saved_posts_public" gorm:"default:true"` // 收藏的帖子是否公开

	// 交互和历史设置
	IsVoteHistoryPublic  bool `json:"is_vote_history_public" gorm:"default:false"` // 投票历史是否公开
	AllowPrivateMessages bool `json:"allow_private_messages" gorm:"default:true"`  // 是否允许私信
}

// NotificationSettings 用户通知设置结构体
type NotificationSettings struct {
	// 系统Notification设置
	SystemNotifications     bool `json:"system_notifications" gorm:"default:true"`     // 系统通知
	WelcomeNotifications    bool `json:"welcome_notifications" gorm:"default:true"`    // 欢迎通知
	ModerationNotifications bool `json:"moderation_notifications" gorm:"default:true"` // 审核通知

	// 社交Notification设置
	NewPostNotifications     bool `json:"new_post_notifications" gorm:"default:true"`     // 新帖子通知
	NewCommentNotifications  bool `json:"new_comment_notifications" gorm:"default:true"`  // 新评论通知
	PostVoteNotifications    bool `json:"post_vote_notifications" gorm:"default:true"`    // 帖子投票通知
	CommentVoteNotifications bool `json:"comment_vote_notifications" gorm:"default:true"` // 评论投票通知

	// 邮件Notification设置
	EmailNotifications bool   `json:"email_notifications" gorm:"default:false"` // 邮件通知
	EmailDigest        bool   `json:"email_digest" gorm:"default:false"`        // 邮件摘要
	EmailFrequency     string `json:"email_frequency" gorm:"default:'daily'"`   // 邮件频率 (daily, weekly, never)

	// 推送Notification设置
	PushNotifications bool `json:"push_notifications" gorm:"default:true"` // 推送通知
	SoundEnabled      bool `json:"sound_enabled" gorm:"default:true"`      // 声音提醒
	VibrationEnabled  bool `json:"vibration_enabled" gorm:"default:true"`  // 震动提醒

	// 静默时间设置
	QuietHoursEnabled bool   `json:"quiet_hours_enabled" gorm:"default:false"` // 启用静默时间
	QuietHoursStart   string `json:"quiet_hours_start" gorm:"default:'22:00'"` // 静默开始时间
	QuietHoursEnd     string `json:"quiet_hours_end" gorm:"default:'08:00'"`   // 静默结束时间
}

// User 用户模型结构体
// 代表论坛系统中的User实体，包含User的基本信息和关联关系
type User struct {
	// 基本字段
	ID           uint   `json:"id" gorm:"primaryKey"`                                  // 用户唯一标识ID（主键）
	Username     string `json:"username" gorm:"uniqueIndex;not null;type:varchar(20)"` // 用户名（唯一索引，不能为空，最大20字符）
	Email        string `json:"email" gorm:"uniqueIndex;not null;type:varchar(255)"`   // 邮箱地址（唯一索引，不能为空）
	Password     string `json:"-" gorm:"not null"`                                     // 密码哈希（JSON序列化时忽略，不能为空）
	Avatar       string `json:"avatar" gorm:"type:varchar(500)"`                       // 头像URL（可选，最大500字符）
	Bio          string `json:"bio" gorm:"type:varchar(500)"`                          // 个人简介（可选，最大500字符）
	Karma        int    `json:"karma" gorm:"default:0;index"`                          // 用户声誉积分（默认值0，有索引用于排行榜）
	OnlineStatus bool   `json:"online_status" gorm:"default:true"`                     // 用户在线状态（默认值true）

	// 统计字段（缓存计算结果，减少实时计算）
	PostCount                  int `json:"post_count" gorm:"default:0"`                   // 发帖数量
	CommentCount               int `json:"comment_count" gorm:"default:0"`                // 评论数量
	FollowersCount             int `json:"followers_count" gorm:"default:0"`              // 粉丝数量
	FollowingCount             int `json:"following_count" gorm:"default:0"`              // 关注数量
	SubscribedCommunitiesCount int `json:"subscribed_communities_count" gorm:"default:0"` // 订阅社区数量

	// 活跃状态字段
	LastActiveAt *time.Time `json:"last_active_at" gorm:"index"`                      // 最后活跃时间（用于在线状态判断，有索引）
	Language     string     `json:"language" gorm:"default:'zh-CN';type:varchar(10)"` // 用户语言偏好

	// 个人信息字段
	Age        *int       `json:"age,omitempty" gorm:"index"`                    // 年龄（可选，有索引用于筛选）
	Gender     string     `json:"gender,omitempty" gorm:"type:varchar(50)"`      // 性别（可选，最大50字符）
	Address    string     `json:"address,omitempty" gorm:"type:varchar(200)"`    // 地址（可选，最大200字符）
	Birthday   *time.Time `json:"birthday,omitempty" gorm:"index"`               // 生日（可选，有索引用于生日提醒）
	Website    string     `json:"website,omitempty" gorm:"type:varchar(200)"`    // 个人网站（可选，最大200字符）
	Occupation string     `json:"occupation,omitempty" gorm:"type:varchar(100)"` // 职业（可选，最大100字符）
	Interests  string     `json:"interests,omitempty" gorm:"type:varchar(500)"`  // 兴趣爱好（可选，最大500字符）

	// 账户状态字段
	IsVerified  bool       `json:"is_verified" gorm:"default:false"`                         // 邮箱是否已验证
	SystemRole  string     `json:"system_role" gorm:"type:varchar(20);default:'user';index"` // 系统角色（user/admin）
	IsBanned    bool       `json:"is_banned" gorm:"default:false;index"`                     // 是否被封禁（有索引用于过滤）
	BannedUntil *time.Time `json:"banned_until,omitempty"`                                   // 封禁到期时间（可选）
	IsBot       bool       `json:"is_bot" gorm:"default:false;index"`                        // 是否为机器人用户
	BotProvider string     `json:"bot_provider,omitempty" gorm:"type:varchar(50)"`           // AI提供商（openai/claude/deepseek）

	// 隐私设置字段（嵌入结构体模式）
	PrivacySettings PrivacySettings `json:"privacy_settings" gorm:"embedded"`

	// Notification设置字段（嵌入结构体模式）
	NotificationSettings NotificationSettings `json:"notification_settings" gorm:"embedded"`

	// GORM标准时间戳字段
	CreatedAt time.Time      `json:"created_at"`     // 创建时间
	UpdatedAt time.Time      `json:"updated_at"`     // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"` // 软删除时间（JSON忽略，有索引）

	// 关联关系-一对多 (指针类型避免循环引用)
	Posts    []*Post    `json:"posts,omitempty" gorm:"foreignKey:UserID"`      // 用户发布的帖子
	Comments []*Comment `json:"comments,omitempty" gorm:"foreignKey:UserID"`   // 用户发表的评论
	Votes    []*Vote    `json:"votes,omitempty" gorm:"foreignKey:UserID"`      // 用户的投票记录
	Messages []*Message `json:"messages,omitempty" gorm:"foreignKey:SenderID"` // 用户发送的私信

	// 关联关系-多对多 (指针类型避免循环引用)
	SavedPosts       []*Post      `json:"saved_posts,omitempty" gorm:"many2many:saved_posts;foreignKey:ID;joinForeignKey:user_id;References:ID;joinReferences:post_id"` // 用户收藏的帖子
	OwnedCommunities []*Community `json:"owned_communities,omitempty" gorm:"foreignKey:OwnerID"`                                                                        // 用户创建的社区
}

// HashPassword 对密码进行哈希加密
// 使用bcrypt算法对明文密码进行加密，并存储到Password字段
// 一个安全的单向加密过程，无法从哈希值推导出原始密码
// 参数：
//
//	password: 要加密的明文密码
//
// 返回：
//
//	error: 加密过程中的错误，成功则返回nil
func (u *User) HashPassword(password string) error {
	// 使用bcrypt默认成本值生成密码哈希
	// DefaultCost 通常是10，提供了安全性和性能的良好平衡
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 将哈希结果存储到User模型中
	u.Password = string(hashedPassword)
	return nil
}
