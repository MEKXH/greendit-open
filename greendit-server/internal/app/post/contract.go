// Package post 提供帖子相关的应用层服务与用例实现
package post

import (
	"context"

	domaincommon "greendit-server/internal/domain/common"
	domainpost "greendit-server/internal/domain/post"
)

// Service 定义帖子模块的应用层接口
// 显式声明应用层需要的方法，不嵌入仓储接口，保持层间隔离
type Service interface {
	// CreatePost 创建帖子（不含标签）
	CreatePost(ctx context.Context, input domainpost.CreateInput) (uint, error)
	// GetPostByID 根据帖子 ID 获取帖子详情
	GetPostByID(ctx context.Context, id uint, viewerID *uint) (*domainpost.Detail, error)
	// GetPosts 获取帖子列表（游标分页）
	GetPosts(ctx context.Context, communityID *uint, userID *uint, sortBy string, limit int, cursor string, viewerID *uint) (*domaincommon.PaginatedListResult[domainpost.ListItem], error)
	// GetPostsWithQuery 带排序、搜索、时间范围条件获取帖子列表（偏移分页）
	GetPostsWithQuery(ctx context.Context, communityID *uint, userID *uint, orderBy, orderDirection, search, timeRange string, page, limit int, viewerID *uint) ([]domainpost.ListItem, int64, error)
	// UpdatePost 更新帖子（不含标签）
	UpdatePost(ctx context.Context, postID uint, userID uint, updates map[string]interface{}) error
	// DeletePost 删除帖子并发布清理事件
	DeletePost(ctx context.Context, postID uint, userID uint) error
	// IncrementViewCount 递增帖子浏览量
	IncrementViewCount(ctx context.Context, postID uint) error

	// CreatePostWithTags 创建帖子并关联标签（应用层编排）
	CreatePostWithTags(ctx context.Context, input domainpost.CreateInput, tagNames []string) (uint, error)
	// UpdatePostWithTags 更新帖子并同步标签关联（应用层编排）
	UpdatePostWithTags(ctx context.Context, postID uint, userID uint, updates map[string]interface{}, tagNames []string) error
}
