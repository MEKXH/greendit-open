package comment

import (
	"context"
	"testing"

	domaincomment "greendit-server/internal/domain/comment"
	"greendit-server/internal/ports"
)

type commentRepoStub struct {
	ports.CommentRepository
	createCommentFn              func(ctx context.Context, input domaincomment.CreateInput) (uint, error)
	getCommentByIDFn             func(ctx context.Context, id uint) (*domaincomment.View, error)
	getCommentsByPostIDFn        func(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error)
	getCommentsByPostIDWithQuery func(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error)
	updateCommentFn              func(ctx context.Context, commentID uint, userID uint, content string) error
	deleteCommentFn              func(ctx context.Context, commentID uint, userID uint) error
	batchVoteStatusFn            func(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error)
}

func (s *commentRepoStub) CreateComment(ctx context.Context, input domaincomment.CreateInput) (uint, error) {
	return s.createCommentFn(ctx, input)
}
func (s *commentRepoStub) GetCommentByID(ctx context.Context, id uint) (*domaincomment.View, error) {
	return s.getCommentByIDFn(ctx, id)
}
func (s *commentRepoStub) GetCommentsByPostID(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error) {
	return s.getCommentsByPostIDFn(ctx, postID, page, limit)
}
func (s *commentRepoStub) GetCommentsByPostIDWithQuery(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error) {
	return s.getCommentsByPostIDWithQuery(ctx, postID, page, limit, orderBy, orderDirection, search, viewerID)
}
func (s *commentRepoStub) UpdateComment(ctx context.Context, commentID uint, userID uint, content string) error {
	return s.updateCommentFn(ctx, commentID, userID, content)
}
func (s *commentRepoStub) DeleteComment(ctx context.Context, commentID uint, userID uint) error {
	return s.deleteCommentFn(ctx, commentID, userID)
}
func (s *commentRepoStub) BatchCheckCommentsVoteStatus(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error) {
	return s.batchVoteStatusFn(ctx, userID, commentIDs)
}

func TestCommentService_CreateAndUpdateValidation(t *testing.T) {
	repo := &commentRepoStub{
		createCommentFn: func(ctx context.Context, input domaincomment.CreateInput) (uint, error) { return 10, nil },
		updateCommentFn: func(ctx context.Context, commentID uint, userID uint, content string) error { return nil },
	}
	svc := NewService(repo).(*service)

	if _, err := svc.CreateComment(context.Background(), domaincomment.CreateInput{Content: ""}); err == nil {
		t.Fatalf("expected validation error")
	}
	if _, err := svc.CreateComment(context.Background(), domaincomment.CreateInput{Content: "ok"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := svc.UpdateComment(context.Background(), 1, 1, ""); err == nil {
		t.Fatalf("expected validation error")
	}
	if err := svc.UpdateComment(context.Background(), 1, 1, "ok"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCommentService_PassThroughMethods(t *testing.T) {
	repo := &commentRepoStub{
		getCommentByIDFn: func(ctx context.Context, id uint) (*domaincomment.View, error) {
			return &domaincomment.View{ID: id}, nil
		},
		getCommentsByPostIDFn: func(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error) {
			return []domaincomment.View{{ID: 1}}, 1, nil
		},
		getCommentsByPostIDWithQuery: func(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error) {
			return []domaincomment.View{{ID: 2}}, 1, nil
		},
		deleteCommentFn: func(ctx context.Context, commentID uint, userID uint) error { return nil },
		batchVoteStatusFn: func(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error) {
			return map[uint]int{1: 1}, nil
		},
	}
	svc := NewService(repo).(*service)

	if _, err := svc.GetCommentByID(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetCommentsByPostID(context.Background(), 1, 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetCommentsByPostIDWithQuery(context.Background(), 1, 1, 10, "created_at", "desc", "go", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.DeleteComment(context.Background(), 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.BatchCheckCommentsVoteStatus(context.Background(), 1, []uint{1, 2}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
