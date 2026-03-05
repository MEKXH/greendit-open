// Package models 帖子模型定义
package models

import (
	"time" // 时间处理包

	"gorm.io/datatypes" // GORM数据类型支持（JSON、JSONB等）
	"gorm.io/gorm"      // GORM ORM库
)

// ContentBlockType 内容块类型枚举
// 定义了Post中支持的Content块类型
type ContentBlockType string

// Content块类型常量定义
const (
	// BlockTypeText 内容块text类型枚举值
	BlockTypeText ContentBlockType = "text" // 文字块：包含纯文本或Markdown内容
	// BlockTypeImage 内容块image类型枚举值
	BlockTypeImage ContentBlockType = "image" // 图片块：包含图片URL和描述
	// BlockTypeVideo 内容块video类型枚举值
	BlockTypeVideo ContentBlockType = "video" // 视频块：包含视频URL和元数据
	// BlockTypeLink 内容块link类型枚举值
	BlockTypeLink ContentBlockType = "link" // 链接块：包含链接URL、标题和描述
	// BlockTypePoll 内容块poll类型枚举值
	BlockTypePoll ContentBlockType = "poll" // 投票块：包含投票选项
)

// ContentBlock 内容块模型
// 代表Post中的一个Content块，可以是文字、图片、视频、链接等
type ContentBlock struct {
	ID     uint             `json:"id" gorm:"primaryKey"`
	PostID uint             `json:"post_id" gorm:"not null;uniqueIndex:idx_post_order"`                             // 所属帖子ID（与Order组成唯一约束）
	Type   ContentBlockType `json:"type" gorm:"not null;type:varchar(20);index:idx_content_blocks_type,priority:1"` // 内容块类型（复合索引）
	Order  int              `json:"order" gorm:"not null;uniqueIndex:idx_post_order"`                               // 排序顺序（与PostID组成唯一约束）

	// 通用Content字段
	Content string `json:"content,omitempty" gorm:"type:text"`       // 文本内容（文字块、链接描述等）
	URL     string `json:"url,omitempty" gorm:"type:varchar(1000)"`  // 资源URL（图片、视频、链接等）
	Title   string `json:"title,omitempty" gorm:"type:varchar(300)"` // 标题（链接标题等）

	// 扩展元数据（JSON格式存储）
	Metadata datatypes.JSON `json:"metadata,omitempty" gorm:"type:jsonb"` // JSON格式的扩展数据（使用JSONB，datatypes.JSON支持自动序列化）

	// 时间戳
	CreatedAt time.Time      `json:"created_at" gorm:"index:idx_content_blocks_type,priority:2"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// PostStatus 帖子状态枚举
type PostStatus string

const (
	// PostStatusDraft 帖子草稿状态枚举值
	PostStatusDraft PostStatus = "draft" // 草稿
	// PostStatusPublished 帖子已发布状态枚举值
	PostStatusPublished PostStatus = "published" // 已发布
	// PostStatusRemoved 帖子已移除状态枚举值
	PostStatusRemoved PostStatus = "removed" // 已删除
	// PostStatusLocked 帖子已锁定状态枚举值
	PostStatusLocked PostStatus = "locked" // 已锁定
	// PostStatusArchived 帖子已归档状态枚举值
	PostStatusArchived PostStatus = "archived" // 已归档
)

// Post 帖子模型结构体
// 代表论坛中的一个Post，支持混合Content类型
type Post struct {
	// 基本字段
	ID        uint   `json:"id" gorm:"primaryKey;index:idx_status_created,priority:3;index:idx_status_score_created,priority:4"` // 帖子唯一标识ID（主键）
	Title     string `json:"title" gorm:"not null;type:varchar(300)"`                                                            // 帖子标题（必填，最大300字符）
	Summary   string `json:"summary,omitempty" gorm:"type:text"`                                                                 // 帖子摘要（可选，用于列表显示）
	Score     int    `json:"score" gorm:"default:0;index;index:idx_status_score_created,priority:2"`                             // 帖子评分（点赞数-点踩数，默认0，有索引用于排序，复合索引用于热门排序）
	ViewCount int    `json:"view_count" gorm:"default:0;index"`                                                                  // 浏览次数（默认0，有索引用于热门排序）

	// 统计字段（缓存计算结果）
	CommentCount int `json:"comment_count" gorm:"default:0"` // 评论数量缓存
	Upvotes      int `json:"upvotes" gorm:"default:0"`       // 点赞数缓存
	Downvotes    int `json:"downvotes" gorm:"default:0"`     // 点踩数缓存

	// 运行时字段（不存储在数据库中，通过关联查询填充）
	UserVote int8 `json:"user_vote" gorm:"-"` // 当前用户的投票状态: 1(赞), -1(踩), 0(未投票)（瞬态字段，API响应时填充）
	IsSaved  bool `json:"is_saved" gorm:"-"`  // 当前用户是否已收藏（瞬态字段，API响应时填充）

	// 审核和管理字段
	Status         PostStatus `json:"status" gorm:"default:'published';type:varchar(20);index;index:idx_status_created,priority:1;index:idx_status_score_created,priority:1"` // 帖子状态（默认已发布，有索引）
	IsPinned       bool       `json:"is_pinned" gorm:"default:false;index"`                                                                                                   // 是否置顶（默认false，有索引）
	IsLocked       bool       `json:"is_locked" gorm:"default:false"`                                                                                                         // 是否锁定评论（默认false）
	ModeratorID    *uint      `json:"moderator_id,omitempty"`                                                                                                                 // 审核者ID（可选）
	ModerationNote string     `json:"moderation_note,omitempty" gorm:"type:text"`                                                                                             // 审核备注（可选）

	// 时间相关字段
	LastCommentAt *time.Time `json:"last_comment_at"` // 最后评论时间（用于活跃度排序）

	// 关联外键
	UserID      uint `json:"user_id" gorm:"not null;index:idx_user_created"`           // 发帖用户ID（必填，用于用户帖子列表）
	CommunityID uint `json:"community_id" gorm:"not null;index:idx_community_created"` // 所属子论坛ID（必填，用于社区帖子列表）

	// GORM标准时间戳字段
	CreatedAt time.Time      `json:"created_at" gorm:"index:idx_user_created,idx_community_created;index:idx_status_created,priority:2;index:idx_status_score_created,priority:3"` // 创建时间（复合索引）
	UpdatedAt time.Time      `json:"updated_at"`                                                                                                                                   // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`                                                                                                                               // 软删除时间（JSON忽略）

	// 关联关系 (使用指针类型避免Swagger循环引用)
	User          *User           `json:"user,omitempty" gorm:"foreignKey:UserID"`                                     // 发帖用户（多对一）
	Community     *Community      `json:"community,omitempty" gorm:"foreignKey:CommunityID"`                           // 所属子论坛（多对一）
	Comments      []*Comment      `json:"comments,omitempty" gorm:"foreignKey:PostID"`                                 // 帖子的评论（一对多）
	Votes         []*Vote         `json:"votes,omitempty" gorm:"foreignKey:PostID"`                                    // 帖子的投票记录（一对多）
	ContentBlocks []*ContentBlock `json:"content_blocks,omitempty" gorm:"foreignKey:PostID;->:select;order:\"order\""` // 帖子的内容块（一对多，按顺序排列）
	Tags          []*Tag          `json:"tags,omitempty" gorm:"many2many:post_tags;"`                                  // 帖子的标签（多对多）
}
