// Package tag 提供标签相关的应用层服务与用例实现
package tag

import (
	"context"

	domaintag "greendit-server/internal/domain/tag"
)

// Service 定义标签模块的应用层接口
type Service interface {
	CreateTag(ctx context.Context, name, color, description string) (*domaintag.Tag, error)
	GetTagByName(ctx context.Context, name string) (*domaintag.Tag, error)
	GetTagByID(ctx context.Context, id uint) (*domaintag.Tag, error)
	GetOrCreateTag(ctx context.Context, name, color, description string) (*domaintag.Tag, error)
	FindOrCreateTags(ctx context.Context, tagNames []string) ([]*domaintag.Tag, error)
	IncrementTagUsage(ctx context.Context, tagID uint) error
	DecrementTagUsage(ctx context.Context, tagID uint) error
	UpdateTag(ctx context.Context, id uint, updates map[string]interface{}) error
	DeleteTag(ctx context.Context, id uint) error
	GetPopularTags(ctx context.Context, limit int) ([]*domaintag.Tag, error)
	SearchTags(ctx context.Context, query string, page, limit int) ([]*domaintag.Tag, int64, error)
	GetTagsByPostID(ctx context.Context, postID uint) ([]*domaintag.Tag, error)
	GetTagsByIDs(ctx context.Context, tagIDs []uint) ([]*domaintag.Tag, error)
	AttachTagsToPost(ctx context.Context, postID uint, tagIDs []uint) error
	DetachTagsFromPost(ctx context.Context, postID uint, tagIDs []uint) error
	UpdatePostTags(ctx context.Context, postID uint, newTagIDs []uint) error
}
