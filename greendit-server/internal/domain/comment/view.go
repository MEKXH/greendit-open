// Package comment 定义评论查询视图相关的领域类型
package comment

import "time"

// UserSummary 评论列表中的用户摘要信息
type UserSummary struct {
	ID         uint   // 用户ID
	Username   string // 用户名
	Avatar     string // 头像URL
	Karma      int    // 声誉值
	IsVerified bool   // 是否认证
	IsBot      bool   // 是否机器人
}

// PostSummary 评论关联帖子的摘要信息
type PostSummary struct {
	ID    uint   // 帖子ID
	Title string // 帖子标题
}

// View 评论查询结果的领域视图
type View struct {
	ID         uint      // 评论ID
	Content    string    // 评论内容
	Score      int       // 得分
	Depth      int       // 嵌套深度
	Upvotes    int       // 点赞数
	Downvotes  int       // 点踩数
	UserVote   int       // 当前用户投票状态
	UserID     uint      // 评论者ID
	PostID     uint      // 帖子ID
	ParentID   *uint     // 父评论ID
	IsEdited   bool      // 是否已编辑
	IsDeleted  bool      // 是否已删除
	IsBotReply bool      // 是否为机器人回复
	CreatedAt  time.Time // 创建时间
	UpdatedAt  time.Time // 更新时间

	User *UserSummary // 评论者信息
	Post *PostSummary // 帖子信息
}
