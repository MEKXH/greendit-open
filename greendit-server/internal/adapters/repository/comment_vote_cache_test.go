package repository

import (
	"context"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/cache/mocks"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

func TestBatchCheckCommentsVoteStatus_CacheHit(t *testing.T) {
	mockCache := new(mocks.MockCacheService)
	// 缓存命中时不会访问 DB，使用空 DB 即可
	dummyDB := &gorm.DB{}

	// 创建带 mock 缓存的仓储
	// notificationRepo、queueService、botMentionHandler 在此方法中未使用，可传 nil
	repo := NewCommentRepository(dummyDB, mockCache, nil, nil, nil)

	userID := uint(1)
	commentIDs := []uint{101, 102, 103}

	// 准备缓存 key
	keyBuilder := cache.NewCacheKeyBuilder("greendit")
	keys := []string{
		keyBuilder.Build(cache.VoteKey, "comment", "1", "101"),
		keyBuilder.Build(cache.VoteKey, "comment", "1", "102"),
		keyBuilder.Build(cache.VoteKey, "comment", "1", "103"),
	}

	// 准备预期的缓存响应
	// 101: 赞成 (1)、102: 反对 (-1)、103: 未投票 (0)
	// 缓存反序列化可能返回 int/int64/float64 等不同类型，此处用 int 简化测试
	cacheResponse := map[string]interface{}{
		keys[0]: 1,
		keys[1]: -1,
		keys[2]: 0,
	}

	// 设置期望：GetMultiple 应以正确的 key 列表被调用
	mockCache.On("GetMultiple", mock.Anything, mock.MatchedBy(func(k []string) bool {
		if len(k) != len(keys) {
			return false
		}
		// 转为 map 便于比较
		m := make(map[string]bool)
		for _, v := range k {
			m[v] = true
		}
		for _, v := range keys {
			if !m[v] {
				return false
			}
		}
		return true
	})).Return(cacheResponse, nil)

	// Execute
	result, err := repo.BatchCheckCommentsVoteStatus(context.Background(), userID, commentIDs)

	// Assert
	assert.NoError(t, err)
	assert.Equal(t, 1, result[101])
	assert.Equal(t, -1, result[102])
	assert.Equal(t, 0, result[103])

	// 验证 mock 期望
	mockCache.AssertExpectations(t)
}
