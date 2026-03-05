package tag

import (
	"context"
	"errors"
	"strings"
	"testing"

	domaintag "greendit-server/internal/domain/tag"
	"greendit-server/internal/errx"
	portmocks "greendit-server/internal/ports/mocks"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCreateTag_ReturnExistingWhenFound(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	existing := &domaintag.Tag{ID: 1, Name: "go"}

	repo.EXPECT().GetTagByName(mock.Anything, "go").Return(existing, nil)

	got, err := svc.CreateTag(ctx, " Go ", " #fff ", " desc ")
	assert.NoError(t, err)
	assert.Equal(t, existing, got)
}

func TestCreateTag_CreateWhenNotFound(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	created := &domaintag.Tag{ID: 2, Name: "go", Color: "#fff", Description: "desc"}

	repo.EXPECT().GetTagByName(mock.Anything, "go").Return(nil, errx.NewNotFoundError("not found"))
	repo.EXPECT().CreateTag(mock.Anything, "go", "#fff", "desc").Return(created, nil)

	got, err := svc.CreateTag(ctx, " Go ", " #fff ", " desc ")
	assert.NoError(t, err)
	assert.Equal(t, created, got)
}

func TestCreateTag_ValidationError(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)

	got, err := svc.CreateTag(context.Background(), " ", "#fff", "desc")
	assert.Nil(t, got)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), domaintag.ErrNameEmpty.Error())
}

func TestCreateTag_RepoLookupError(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	repoErr := errx.NewInternalError("db down")

	repo.EXPECT().GetTagByName(mock.Anything, "go").Return(nil, repoErr)

	got, err := svc.CreateTag(ctx, "go", "#fff", "desc")
	assert.Nil(t, got)
	assert.ErrorIs(t, err, repoErr)
}

func TestGetTagByName_NormalizesInput(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	tag := &domaintag.Tag{ID: 1, Name: "go"}

	repo.EXPECT().GetTagByName(mock.Anything, "go").Return(tag, nil)

	got, err := svc.GetTagByName(ctx, " Go ")
	assert.NoError(t, err)
	assert.Equal(t, tag, got)
}

func TestFindOrCreateTags_DeduplicateAndNormalize(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()

	repo.EXPECT().FindOrCreateTags(mock.Anything, []string{"go", "redis"}).Return([]*domaintag.Tag{
		{ID: 1, Name: "go"},
		{ID: 2, Name: "redis"},
	}, nil)

	tags, err := svc.FindOrCreateTags(ctx, []string{" Go ", "go", "", "Redis"})
	assert.NoError(t, err)
	assert.Len(t, tags, 2)
}

func TestFindOrCreateTags_InvalidName(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)

	_, err := svc.FindOrCreateTags(context.Background(), []string{strings.Repeat("a", domaintag.NameMaxLength+1)})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), domaintag.ErrNameTooLong.Error())
}

func TestFindOrCreateTags_EmptyInput(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)

	tags, err := svc.FindOrCreateTags(context.Background(), []string{})
	assert.NoError(t, err)
	assert.Empty(t, tags)
}

func TestUpdateTag_NormalizeUpdates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()

	repo.EXPECT().
		UpdateTag(mock.Anything, uint(1), mock.MatchedBy(func(updates map[string]interface{}) bool {
			return updates["name"] == "go" && updates["color"] == "#fff" && updates["description"] == "desc"
		})).
		Return(nil)

	err := svc.UpdateTag(ctx, 1, map[string]interface{}{
		"name":        " Go ",
		"color":       " #fff ",
		"description": " desc ",
	})
	assert.NoError(t, err)
}

func TestUpdateTag_InvalidName(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)

	err := svc.UpdateTag(context.Background(), 1, map[string]interface{}{"name": " "})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), domaintag.ErrNameEmpty.Error())
}

func TestSearchTags_NormalizeQuery(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()

	repo.EXPECT().SearchTags(mock.Anything, "go", 1, 10).Return([]*domaintag.Tag{{ID: 1, Name: "go"}}, int64(1), nil)

	tags, total, err := svc.SearchTags(ctx, " Go ", 1, 10)
	assert.NoError(t, err)
	assert.Len(t, tags, 1)
	assert.Equal(t, int64(1), total)
}

func TestGetTagByID_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	expected := &domaintag.Tag{ID: 7, Name: "backend"}

	repo.EXPECT().GetTagByID(mock.Anything, uint(7)).Return(expected, nil)

	got, err := svc.GetTagByID(ctx, 7)
	assert.NoError(t, err)
	assert.Equal(t, expected, got)
}

func TestGetOrCreateTag_DelegatesToCreateFlow(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	created := &domaintag.Tag{ID: 9, Name: "ops", Color: "#111111", Description: "ops tag"}

	repo.EXPECT().GetTagByName(mock.Anything, "ops").Return(nil, errx.NewNotFoundError("not found"))
	repo.EXPECT().CreateTag(mock.Anything, "ops", "#111111", "ops tag").Return(created, nil)

	got, err := svc.GetOrCreateTag(ctx, " Ops ", " #111111 ", " ops tag ")
	assert.NoError(t, err)
	assert.Equal(t, created, got)
}

func TestIncrementTagUsage_DelegatesAndPropagatesError(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	repoErr := errors.New("increment failed")

	repo.EXPECT().IncrementTagUsage(mock.Anything, uint(5)).Return(repoErr)

	err := svc.IncrementTagUsage(ctx, 5)
	assert.ErrorIs(t, err, repoErr)
}

func TestDecrementTagUsage_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()

	repo.EXPECT().DecrementTagUsage(mock.Anything, uint(5)).Return(nil)

	err := svc.DecrementTagUsage(ctx, 5)
	assert.NoError(t, err)
}

func TestDeleteTag_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()

	repo.EXPECT().DeleteTag(mock.Anything, uint(3)).Return(nil)

	err := svc.DeleteTag(ctx, 3)
	assert.NoError(t, err)
}

func TestGetPopularTags_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	expected := []*domaintag.Tag{
		{ID: 1, Name: "go"},
		{ID: 2, Name: "redis"},
	}

	repo.EXPECT().GetPopularTags(mock.Anything, 10).Return(expected, nil)

	tags, err := svc.GetPopularTags(ctx, 10)
	assert.NoError(t, err)
	assert.Equal(t, expected, tags)
}

func TestGetTagsByPostID_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	expected := []*domaintag.Tag{{ID: 1, Name: "go"}}

	repo.EXPECT().GetTagsByPostID(mock.Anything, uint(42)).Return(expected, nil)

	tags, err := svc.GetTagsByPostID(ctx, 42)
	assert.NoError(t, err)
	assert.Equal(t, expected, tags)
}

func TestGetTagsByIDs_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	tagIDs := []uint{2, 4, 8}
	expected := []*domaintag.Tag{
		{ID: 2, Name: "go"},
		{ID: 4, Name: "db"},
		{ID: 8, Name: "cache"},
	}

	repo.EXPECT().GetTagsByIDs(mock.Anything, tagIDs).Return(expected, nil)

	tags, err := svc.GetTagsByIDs(ctx, tagIDs)
	assert.NoError(t, err)
	assert.Equal(t, expected, tags)
}

func TestAttachTagsToPost_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	tagIDs := []uint{1, 3}

	repo.EXPECT().AttachTagsToPost(mock.Anything, uint(10), tagIDs).Return(nil)

	err := svc.AttachTagsToPost(ctx, 10, tagIDs)
	assert.NoError(t, err)
}

func TestDetachTagsFromPost_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	tagIDs := []uint{1, 3}

	repo.EXPECT().DetachTagsFromPost(mock.Anything, uint(10), tagIDs).Return(nil)

	err := svc.DetachTagsFromPost(ctx, 10, tagIDs)
	assert.NoError(t, err)
}

func TestUpdatePostTags_Delegates(t *testing.T) {
	repo := portmocks.NewMockTagRepository(t)
	svc := NewService(repo)
	ctx := context.Background()
	newTagIDs := []uint{9, 7, 5}

	repo.EXPECT().UpdatePostTags(mock.Anything, uint(88), newTagIDs).Return(nil)

	err := svc.UpdatePostTags(ctx, 88, newTagIDs)
	assert.NoError(t, err)
}
