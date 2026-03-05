// Package post 定义帖子创建输入
package post

// CreateInput 创建帖子的输入数据
type CreateInput struct {
	Title         string              // 帖子标题
	Summary       string              // 帖子摘要（可选）
	UserID        uint                // 作者ID
	CommunityID   uint                // 社区ID
	ContentBlocks []ContentBlockInput // 内容块列表
}
