// Package post 定义帖子相关的领域类型
package post

import "time"

// ContentBlockType 内容块类型枚举
type ContentBlockType string

const (
	// BlockTypeText 内容块text类型枚举值
	BlockTypeText ContentBlockType = "text" // 文本
	// BlockTypeImage 内容块image类型枚举值
	BlockTypeImage ContentBlockType = "image" // 图片
	// BlockTypeVideo 内容块video类型枚举值
	BlockTypeVideo ContentBlockType = "video" // 视频
	// BlockTypeLink 内容块link类型枚举值
	BlockTypeLink ContentBlockType = "link" // 链接
	// BlockTypePoll 内容块poll类型枚举值
	BlockTypePoll ContentBlockType = "poll" // 投票
)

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

// ContentBlock 帖子内容块
type ContentBlock struct {
	ID       uint                   // 内容块ID
	Type     ContentBlockType       // 内容块类型
	Order    int                    // 排序顺序
	Content  string                 // 文本内容
	URL      string                 // 媒体链接（图片/视频/链接）
	Title    string                 // 内容块标题
	Metadata map[string]interface{} // 扩展元数据（如投票选项）
}

// ContentBlockInput 更新帖子时的内容块输入
type ContentBlockInput struct {
	Type     ContentBlockType       // 内容块类型
	Order    int                    // 排序顺序
	Content  string                 // 文本内容
	URL      string                 // 媒体链接
	Title    string                 // 内容块标题
	Metadata map[string]interface{} // 扩展元数据
}

// Tag 帖子标签
type Tag struct {
	ID          uint   // 标签ID
	Name        string // 标签名称
	Color       string // 标签颜色
	Description string // 标签描述
	UsageCount  int    // 使用次数
}

// UserSummary 帖子详情中的用户摘要信息
type UserSummary struct {
	ID         uint   // 用户ID
	Username   string // 用户名
	Avatar     string // 头像URL
	Karma      int    // 声誉值
	IsVerified bool   // 是否认证
}

// UserMinimal 帖子列表中的用户最小信息
type UserMinimal struct {
	ID       uint   // 用户ID
	Username string // 用户名
	Avatar   string // 头像URL
}

// CommunitySummary 帖子详情中的社区摘要信息
type CommunitySummary struct {
	ID          uint   // 社区ID
	Name        string // 社区名称
	Title       string // 社区标题
	Description string // 社区描述
	Icon        string // 社区图标
	Subscribers int    // 订阅人数
	IsPrivate   bool   // 是否私有
}

// CommunityMinimal 帖子列表中的社区最小信息
type CommunityMinimal struct {
	ID   uint   // 社区ID
	Name string // 社区名称
	Icon string // 社区图标
}

// Detail 帖子详情领域视图
type Detail struct {
	ID           uint       // 帖子ID
	Title        string     // 帖子标题
	Summary      string     // 帖子摘要
	Score        int        // 得分（ upvotes - downvotes ）
	ViewCount    int        // 查看次数
	CommentCount int        // 评论数量
	Upvotes      int        // 点赞数
	Downvotes    int        // 点踩数
	Status       PostStatus // 帖子状态
	IsPinned     bool       // 是否置顶
	IsLocked     bool       // 是否锁定
	IsSaved      bool       // 是否收藏
	UserVote     int        // 当前用户投票状态
	UserID       uint       // 作者ID
	CommunityID  uint       // 社区ID
	CreatedAt    time.Time  // 创建时间
	UpdatedAt    time.Time  // 更新时间

	User          *UserSummary      // 作者信息
	Community     *CommunitySummary // 社区信息
	ContentBlocks []ContentBlock    // 内容块列表
	Tags          []Tag             // 标签列表
}

// ListItem 帖子列表项领域视图
type ListItem struct {
	ID           uint       // 帖子ID
	Title        string     // 帖子标题
	Summary      string     // 帖子摘要
	Score        int        // 得分
	ViewCount    int        // 查看次数
	CommentCount int        // 评论数量
	Status       PostStatus // 帖子状态
	IsPinned     bool       // 是否置顶
	IsSaved      *bool      // 是否收藏
	UserVote     *int       // 当前用户投票状态
	UserID       uint       // 作者ID
	CommunityID  uint       // 社区ID
	CreatedAt    time.Time  // 创建时间

	User      *UserMinimal      // 作者信息
	Community *CommunityMinimal // 社区信息

	Cursor     string // 游标（用于分页）
	NextCursor string // 下一页游标
}
