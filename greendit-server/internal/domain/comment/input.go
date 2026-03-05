// Package comment 定义评论输入相关的领域类型
package comment

// CreateInput 创建评论的输入数据
type CreateInput struct {
	Content  string // 评论内容
	UserID   uint   // 评论者ID
	PostID   uint   // 所属帖子ID
	ParentID *uint  // 父评论ID（用于回复）
}
