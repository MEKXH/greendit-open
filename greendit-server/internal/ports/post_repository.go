package ports

import (
	"context"

	domaincommon "greendit-server/internal/domain/common"
	domainpost "greendit-server/internal/domain/post"
)

// PostRepository 定义帖子相关的数据访问接口（由适配器实现）
type PostRepository interface {
	CreatePost(ctx context.Context, input domainpost.CreateInput) (uint, error)
	GetPostByID(ctx context.Context, id uint, viewerID *uint) (*domainpost.Detail, error)
	GetPosts(ctx context.Context, communityID *uint, userID *uint, sortBy string, limit int, cursor string, viewerID *uint) (*domaincommon.PaginatedListResult[domainpost.ListItem], error)
	GetPostsWithQuery(ctx context.Context, communityID *uint, userID *uint, orderBy, orderDirection, search, timeRange string, page, limit int, viewerID *uint) ([]domainpost.ListItem, int64, error)
	UpdatePost(ctx context.Context, postID uint, userID uint, updates map[string]interface{}) error
	DeletePost(ctx context.Context, postID uint, userID uint) error
	IncrementViewCount(ctx context.Context, postID uint) error
}
