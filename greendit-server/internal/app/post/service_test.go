// Package post 提供帖子相关的应用层服务与用例实现
// 包含Post服务相关的单元测试
package post

import (
	"context"
	"errors"
	"testing"

	domaincommon "greendit-server/internal/domain/common"
	domainpost "greendit-server/internal/domain/post"
	domaintag "greendit-server/internal/domain/tag"
	"greendit-server/internal/infra/queue"
	queuemocks "greendit-server/internal/infra/queue/mocks"
	portmocks "greendit-server/internal/ports/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- helpers ---

func validCreateInput() domainpost.CreateInput {
	return domainpost.CreateInput{
		Title:       "测试帖子标题",
		UserID:      1,
		CommunityID: 10,
		ContentBlocks: []domainpost.ContentBlockInput{
			{Type: domainpost.BlockTypeText, Content: "这是正文内容"},
		},
	}
}

func newPostTestService(t *testing.T) (*service, *portmocks.MockPostRepository, *portmocks.MockTagRepository, *queuemocks.MockQueueService) {
	postRepo := portmocks.NewMockPostRepository(t)
	tagRepo := portmocks.NewMockTagRepository(t)
	queueSvc := queuemocks.NewMockQueueService(t)
	svc := NewService(postRepo, tagRepo, queueSvc).(*service)
	return svc, postRepo, tagRepo, queueSvc
}

func newPostTestServiceNoQueue(t *testing.T) (*service, *portmocks.MockPostRepository, *portmocks.MockTagRepository) {
	postRepo := portmocks.NewMockPostRepository(t)
	tagRepo := portmocks.NewMockTagRepository(t)
	svc := NewService(postRepo, tagRepo, nil).(*service)
	return svc, postRepo, tagRepo
}

// ======================== CreatePostWithTags ========================

func TestCreatePostWithTags_Success_NoTags(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()

	postRepo.EXPECT().CreatePost(mock.Anything, mock.AnythingOfType("post.CreateInput")).Return(uint(42), nil)

	postID, err := svc.CreatePostWithTags(ctx, input, nil)

	assert.NoError(t, err)
	assert.Equal(t, uint(42), postID)
}

func TestCreatePostWithTags_Success_WithTags(t *testing.T) {
	svc, postRepo, tagRepo, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	tagNames := []string{"golang", "redis"}

	postRepo.EXPECT().CreatePost(mock.Anything, mock.AnythingOfType("post.CreateInput")).Return(uint(42), nil)
	tagRepo.EXPECT().FindOrCreateTags(mock.Anything, tagNames).Return([]*domaintag.Tag{
		{ID: 1, Name: "golang"},
		{ID: 2, Name: "redis"},
	}, nil)
	tagRepo.EXPECT().AttachTagsToPost(mock.Anything, uint(42), []uint{1, 2}).Return(nil)

	postID, err := svc.CreatePostWithTags(ctx, input, tagNames)

	assert.NoError(t, err)
	assert.Equal(t, uint(42), postID)
}

func TestCreatePostWithTags_ValidationError_EmptyTitle(t *testing.T) {
	svc, _, _, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	input.Title = ""

	_, err := svc.CreatePostWithTags(ctx, input, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "标题")
}

func TestCreatePostWithTags_ValidationError_NoContentBlocks(t *testing.T) {
	svc, _, _, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	input.ContentBlocks = nil

	_, err := svc.CreatePostWithTags(ctx, input, nil)

	assert.Error(t, err)
}

func TestCreatePostWithTags_RepoCreateError(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	dbErr := errors.New("db connection lost")

	postRepo.EXPECT().CreatePost(mock.Anything, mock.AnythingOfType("post.CreateInput")).Return(uint(0), dbErr)

	_, err := svc.CreatePostWithTags(ctx, input, nil)

	assert.ErrorIs(t, err, dbErr)
}

func TestCreatePostWithTags_FindOrCreateTagsError_Degrades(t *testing.T) {
	svc, postRepo, tagRepo, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	tagNames := []string{"broken-tag"}

	postRepo.EXPECT().CreatePost(mock.Anything, mock.AnythingOfType("post.CreateInput")).Return(uint(42), nil)
	tagRepo.EXPECT().FindOrCreateTags(mock.Anything, tagNames).Return(nil, errors.New("tag db error"))

	// Post应该仍然创建成功（降级处理）
	postID, err := svc.CreatePostWithTags(ctx, input, tagNames)

	assert.NoError(t, err)
	assert.Equal(t, uint(42), postID)
}

func TestCreatePostWithTags_AttachTagsError_Degrades(t *testing.T) {
	svc, postRepo, tagRepo, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	tagNames := []string{"golang"}

	postRepo.EXPECT().CreatePost(mock.Anything, mock.AnythingOfType("post.CreateInput")).Return(uint(42), nil)
	tagRepo.EXPECT().FindOrCreateTags(mock.Anything, tagNames).Return([]*domaintag.Tag{
		{ID: 1, Name: "golang"},
	}, nil)
	tagRepo.EXPECT().AttachTagsToPost(mock.Anything, uint(42), []uint{1}).Return(errors.New("attach failed"))

	// Post应该仍然创建成功（降级处理，但有日志）
	postID, err := svc.CreatePostWithTags(ctx, input, tagNames)

	assert.NoError(t, err)
	assert.Equal(t, uint(42), postID)
}

func TestCreatePostWithTags_EmptyTagsReturned(t *testing.T) {
	svc, postRepo, tagRepo, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	tagNames := []string{"empty"}

	postRepo.EXPECT().CreatePost(mock.Anything, mock.AnythingOfType("post.CreateInput")).Return(uint(42), nil)
	tagRepo.EXPECT().FindOrCreateTags(mock.Anything, tagNames).Return([]*domaintag.Tag{}, nil)

	// 不应该调用 AttachTagsToPost
	postID, err := svc.CreatePostWithTags(ctx, input, tagNames)

	assert.NoError(t, err)
	assert.Equal(t, uint(42), postID)
}

func TestCreatePostWithTags_TitleNormalization(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()
	input.Title = "  带空格的标题  "

	postRepo.EXPECT().CreatePost(mock.Anything, mock.MatchedBy(func(input domainpost.CreateInput) bool {
		return input.Title == "带空格的标题" // 验证标题已被 trim
	})).Return(uint(42), nil)

	postID, err := svc.CreatePostWithTags(ctx, input, nil)

	assert.NoError(t, err)
	assert.Equal(t, uint(42), postID)
}

func TestCreatePost_DelegatesToCreatePostWithTags(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	input := validCreateInput()

	postRepo.EXPECT().CreatePost(mock.Anything, mock.AnythingOfType("post.CreateInput")).Return(uint(100), nil)

	postID, err := svc.CreatePost(ctx, input)

	assert.NoError(t, err)
	assert.Equal(t, uint(100), postID)
}

// ======================== UpdatePostWithTags ========================

func TestUpdatePostWithTags_FieldUpdate(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	updates := map[string]interface{}{"title": "新标题"}

	postRepo.EXPECT().UpdatePost(mock.Anything, uint(42), uint(1), mock.Anything).Return(nil)

	err := svc.UpdatePostWithTags(ctx, 42, 1, updates, nil)

	assert.NoError(t, err)
}

func TestUpdatePostWithTags_TagsOnly(t *testing.T) {
	svc, _, tagRepo, _ := newPostTestService(t)
	ctx := context.Background()
	updates := map[string]interface{}{}
	tagNames := []string{"new-tag"}

	tagRepo.EXPECT().FindOrCreateTags(mock.Anything, tagNames).Return([]*domaintag.Tag{
		{ID: 5, Name: "new-tag"},
	}, nil)
	tagRepo.EXPECT().UpdatePostTags(mock.Anything, uint(42), []uint{5}).Return(nil)

	err := svc.UpdatePostWithTags(ctx, 42, 1, updates, tagNames)

	assert.NoError(t, err)
}

func TestUpdatePostWithTags_FindOrCreateTagsError(t *testing.T) {
	svc, _, tagRepo, _ := newPostTestService(t)
	ctx := context.Background()
	updates := map[string]interface{}{}
	tagNames := []string{"broken"}

	tagRepo.EXPECT().FindOrCreateTags(mock.Anything, tagNames).Return(nil, errors.New("tag db error"))

	err := svc.UpdatePostWithTags(ctx, 42, 1, updates, tagNames)

	assert.Error(t, err)
}

func TestUpdatePostWithTags_RepoUpdateError(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	updates := map[string]interface{}{"title": "新标题"}
	dbErr := errors.New("update failed")

	postRepo.EXPECT().UpdatePost(mock.Anything, uint(42), uint(1), mock.Anything).Return(dbErr)

	err := svc.UpdatePostWithTags(ctx, 42, 1, updates, nil)

	assert.ErrorIs(t, err, dbErr)
}

func TestUpdatePost_DelegatesToUpdatePostWithTags(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	updates := map[string]interface{}{"title": "更新后的标题"}

	postRepo.EXPECT().UpdatePost(mock.Anything, uint(42), uint(1), mock.Anything).Return(nil)

	err := svc.UpdatePost(ctx, 42, 1, updates)

	assert.NoError(t, err)
}

func TestValidateAndPrepareUpdate_Branches(t *testing.T) {
	t.Run("invalid update without tag update returns error", func(t *testing.T) {
		updates := map[string]interface{}{"unknown_field": "v"}
		cleaned, err := validateAndPrepareUpdate(1, 1, updates, nil)
		assert.Nil(t, cleaned)
		assert.Error(t, err)
	})

	t.Run("tag update only allows empty cleaned map", func(t *testing.T) {
		updates := map[string]interface{}{"unknown_field": "v"}
		cleaned, err := validateAndPrepareUpdate(1, 1, updates, []string{"golang"})
		assert.NoError(t, err)
		assert.Equal(t, map[string]interface{}{}, cleaned)
	})

	t.Run("content blocks are preserved after validation", func(t *testing.T) {
		blocks := []domainpost.ContentBlockInput{
			{Type: domainpost.BlockTypeText, Content: "正文"},
		}
		updates := map[string]interface{}{
			"title":                 "新标题",
			"content_blocks_update": blocks,
		}

		cleaned, err := validateAndPrepareUpdate(1, 1, updates, nil)
		assert.NoError(t, err)
		assert.Equal(t, "新标题", cleaned["title"])
		assert.Equal(t, blocks, cleaned["content_blocks_update"])
	})

	t.Run("invalid content blocks with no tag update returns error", func(t *testing.T) {
		updates := map[string]interface{}{
			"content_blocks_update": []domainpost.ContentBlockInput{
				{Type: "bad-type", Content: "x"},
			},
		}

		cleaned, err := validateAndPrepareUpdate(1, 1, updates, nil)
		assert.Nil(t, cleaned)
		assert.Error(t, err)
	})
}

// ======================== DeletePost ========================

func TestDeletePost_Success_QueueUnavailable(t *testing.T) {
	svc, postRepo, _ := newPostTestServiceNoQueue(t)
	ctx := context.Background()

	postRepo.EXPECT().DeletePost(mock.Anything, uint(42), uint(1)).Return(nil)

	// queueService 为 nil，降级跳过事件发布
	err := svc.DeletePost(ctx, 42, 1)

	assert.NoError(t, err)
}

func TestDeletePost_RepoError(t *testing.T) {
	svc, postRepo, _ := newPostTestServiceNoQueue(t)
	ctx := context.Background()
	dbErr := errors.New("delete failed")

	postRepo.EXPECT().DeletePost(mock.Anything, uint(42), uint(1)).Return(dbErr)

	err := svc.DeletePost(ctx, 42, 1)

	assert.ErrorIs(t, err, dbErr)
}

func TestDeletePost_Success_QueueConnected_PublishesCleanupEvent(t *testing.T) {
	svc, postRepo, _, queueSvc := newPostTestService(t)
	ctx := context.Background()

	postRepo.EXPECT().DeletePost(mock.Anything, uint(42), uint(1)).Return(nil)
	queueSvc.EXPECT().IsConnected().Return(true).Once()
	queueSvc.EXPECT().SendMessage("post.cleanup", mock.MatchedBy(func(msg *queue.QueueMessage) bool {
		if msg == nil {
			return false
		}
		return msg.Type == queue.MessageTypePostDeleted &&
			msg.UserID == uint(1) &&
			msg.Content == "帖子已删除" &&
			msg.Data["post_id"] == uint(42)
	})).Return(nil).Once()

	err := svc.DeletePost(ctx, 42, 1)

	assert.NoError(t, err)
}

func TestDeletePost_Success_QueueConfiguredButDisconnected(t *testing.T) {
	svc, postRepo, _, queueSvc := newPostTestService(t)
	ctx := context.Background()

	postRepo.EXPECT().DeletePost(mock.Anything, uint(42), uint(1)).Return(nil)
	queueSvc.EXPECT().IsConnected().Return(false).Once()

	err := svc.DeletePost(ctx, 42, 1)

	assert.NoError(t, err)
}

// ======================== Delegation methods ========================

func TestGetPostByID_Delegates(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	viewerID := uint(1)
	expected := &domainpost.Detail{ID: 42, Title: "Test"}

	postRepo.EXPECT().GetPostByID(mock.Anything, uint(42), &viewerID).Return(expected, nil)

	result, err := svc.GetPostByID(ctx, 42, &viewerID)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetPosts_Delegates(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	communityID := uint(10)
	userID := uint(2)
	viewerID := uint(3)
	expected := &domaincommon.PaginatedListResult[domainpost.ListItem]{
		Data: []domainpost.ListItem{
			{ID: 1, Title: "post-1"},
		},
		NextCursor: "cursor-1",
		HasMore:    true,
	}

	postRepo.EXPECT().GetPosts(
		mock.Anything,
		&communityID,
		&userID,
		"hot",
		20,
		"cursor-0",
		&viewerID,
	).Return(expected, nil)

	result, err := svc.GetPosts(ctx, &communityID, &userID, "hot", 20, "cursor-0", &viewerID)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
}

func TestGetPostsWithQuery_Delegates(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()
	communityID := uint(10)
	userID := uint(2)
	viewerID := uint(3)
	expectedItems := []domainpost.ListItem{
		{ID: 11, Title: "golang post"},
	}
	expectedTotal := int64(1)

	postRepo.EXPECT().GetPostsWithQuery(
		mock.Anything,
		&communityID,
		&userID,
		"created_at",
		"desc",
		"golang",
		"week",
		2,
		15,
		&viewerID,
	).Return(expectedItems, expectedTotal, nil)

	items, total, err := svc.GetPostsWithQuery(
		ctx,
		&communityID,
		&userID,
		"created_at",
		"desc",
		"golang",
		"week",
		2,
		15,
		&viewerID,
	)

	assert.NoError(t, err)
	assert.Equal(t, expectedItems, items)
	assert.Equal(t, expectedTotal, total)
}

func TestIncrementViewCount_Delegates(t *testing.T) {
	svc, postRepo, _, _ := newPostTestService(t)
	ctx := context.Background()

	postRepo.EXPECT().IncrementViewCount(mock.Anything, uint(42)).Return(nil)

	err := svc.IncrementViewCount(ctx, 42)

	assert.NoError(t, err)
}
