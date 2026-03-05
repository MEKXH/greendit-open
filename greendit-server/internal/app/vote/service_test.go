// Package vote 提供投票相关的应用层服务与用例实现
// 包含投票服务相关的单元测试
package vote

import (
	"context"
	"errors"
	"testing"

	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/ports/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// newTestService 创建测试用的 service 实例和 mock repo
func newTestService(t *testing.T) (*service, *mocks.MockVoteRepository) {
	repo := mocks.NewMockVoteRepository(t)
	svc := NewService(repo).(*service)
	return svc, repo
}

// ======================== VotePost ========================

func TestVotePost_Success(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	expected := &domainvote.Result{
		TargetID:   1,
		TargetType: "post",
		Score:      10,
		Upvotes:    8,
		Downvotes:  2,
		UserVote:   domainvote.UserVoteUpvote,
		Action:     domainvote.VoteActionCreated,
	}

	repo.EXPECT().VotePost(mock.Anything, uint(1), uint(42), 1).Return(expected, nil)

	result, err := svc.VotePost(ctx, 1, 42, 1)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	repo.AssertExpectations(t)
}

func TestVotePost_RepoError(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	repoErr := errors.New("db connection failed")

	repo.EXPECT().VotePost(mock.Anything, uint(1), uint(42), 1).Return(nil, repoErr)

	result, err := svc.VotePost(ctx, 1, 42, 1)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, repoErr)
	repo.AssertExpectations(t)
}

func TestVotePost_Downvote(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	expected := &domainvote.Result{
		TargetID:   1,
		TargetType: "post",
		Action:     domainvote.VoteActionCreated,
		UserVote:   domainvote.UserVoteDownvote,
	}

	repo.EXPECT().VotePost(mock.Anything, uint(1), uint(42), -1).Return(expected, nil)

	result, err := svc.VotePost(ctx, 1, 42, -1)

	assert.NoError(t, err)
	assert.Equal(t, domainvote.UserVoteDownvote, result.UserVote)
	repo.AssertExpectations(t)
}

// ======================== VoteComment ========================

func TestVoteComment_Success(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	expected := &domainvote.Result{
		TargetID:   99,
		TargetType: "comment",
		Action:     domainvote.VoteActionCreated,
	}

	repo.EXPECT().VoteComment(mock.Anything, uint(1), uint(99), 1).Return(expected, nil)

	result, err := svc.VoteComment(ctx, 1, 99, 1)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	repo.AssertExpectations(t)
}

func TestVoteComment_RepoError(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	repoErr := errors.New("comment not found")

	repo.EXPECT().VoteComment(mock.Anything, uint(1), uint(99), -1).Return(nil, repoErr)

	result, err := svc.VoteComment(ctx, 1, 99, -1)

	assert.Nil(t, result)
	assert.ErrorIs(t, err, repoErr)
	repo.AssertExpectations(t)
}

// ======================== GetUserVoteOnPost ========================

func TestGetUserVoteOnPost_Upvote(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	repo.EXPECT().GetUserVoteOnPost(mock.Anything, uint(1), uint(42)).
		Return(domainvote.UserVoteUpvote, nil)

	status, err := svc.GetUserVoteOnPost(ctx, 1, 42)

	assert.NoError(t, err)
	assert.Equal(t, domainvote.UserVoteUpvote, status)
	repo.AssertExpectations(t)
}

func TestGetUserVoteOnPost_NoVote(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	repo.EXPECT().GetUserVoteOnPost(mock.Anything, uint(1), uint(42)).
		Return(domainvote.UserVoteNone, nil)

	status, err := svc.GetUserVoteOnPost(ctx, 1, 42)

	assert.NoError(t, err)
	assert.Equal(t, domainvote.UserVoteNone, status)
	repo.AssertExpectations(t)
}

// ======================== GetUserVoteOnComment ========================

func TestGetUserVoteOnComment_Downvote(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	repo.EXPECT().GetUserVoteOnComment(mock.Anything, uint(1), uint(55)).
		Return(domainvote.UserVoteDownvote, nil)

	status, err := svc.GetUserVoteOnComment(ctx, 1, 55)

	assert.NoError(t, err)
	assert.Equal(t, domainvote.UserVoteDownvote, status)
	repo.AssertExpectations(t)
}

// ======================== BatchGetUserVotesOnPosts ========================

func TestBatchGetUserVotesOnPosts_Success(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	postIDs := []uint{1, 2, 3}
	expected := map[uint]domainvote.UserVoteStatus{
		1: domainvote.UserVoteUpvote,
		2: domainvote.UserVoteDownvote,
		3: domainvote.UserVoteNone,
	}

	repo.EXPECT().BatchGetUserVotesOnPosts(mock.Anything, uint(1), postIDs).Return(expected, nil)

	result, err := svc.BatchGetUserVotesOnPosts(ctx, 1, postIDs)

	assert.NoError(t, err)
	assert.Equal(t, expected, result)
	repo.AssertExpectations(t)
}

func TestBatchGetUserVotesOnPosts_EmptyList(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	empty := map[uint]domainvote.UserVoteStatus{}

	repo.EXPECT().BatchGetUserVotesOnPosts(mock.Anything, uint(1), []uint{}).Return(empty, nil)

	result, err := svc.BatchGetUserVotesOnPosts(ctx, 1, []uint{})

	assert.NoError(t, err)
	assert.Empty(t, result)
	repo.AssertExpectations(t)
}

func TestBatchGetUserVotesOnPosts_RepoError(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	repoErr := errors.New("batch query failed")

	repo.EXPECT().BatchGetUserVotesOnPosts(mock.Anything, uint(1), []uint{1, 2}).Return(nil, repoErr)

	result, err := svc.BatchGetUserVotesOnPosts(ctx, 1, []uint{1, 2})

	assert.Nil(t, result)
	assert.ErrorIs(t, err, repoErr)
	repo.AssertExpectations(t)
}

// ======================== RemoveVote ========================

func TestRemoveVote_Post(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	postID := uint(42)

	repo.EXPECT().RemoveVote(mock.Anything, uint(1), &postID, (*uint)(nil)).Return(nil)

	err := svc.RemoveVote(ctx, 1, &postID, nil)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestRemoveVote_Comment(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	commentID := uint(99)

	repo.EXPECT().RemoveVote(mock.Anything, uint(1), (*uint)(nil), &commentID).Return(nil)

	err := svc.RemoveVote(ctx, 1, nil, &commentID)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestRemoveVote_RepoError(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	postID := uint(42)
	repoErr := errors.New("vote not found")

	repo.EXPECT().RemoveVote(mock.Anything, uint(1), &postID, (*uint)(nil)).Return(repoErr)

	err := svc.RemoveVote(ctx, 1, &postID, nil)

	assert.ErrorIs(t, err, repoErr)
	repo.AssertExpectations(t)
}

// ======================== Shutdown ========================

func TestShutdown_Success(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	repo.EXPECT().Shutdown(mock.Anything).Return(nil)

	err := svc.Shutdown(ctx)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestShutdown_FlushError(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()
	flushErr := errors.New("redis unavailable")

	repo.EXPECT().Shutdown(mock.Anything).Return(flushErr)

	err := svc.Shutdown(ctx)

	assert.ErrorIs(t, err, flushErr)
	repo.AssertExpectations(t)
}
