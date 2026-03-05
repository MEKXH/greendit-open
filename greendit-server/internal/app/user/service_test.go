package user

import (
	"context"
	"errors"
	"testing"

	domaincomment "greendit-server/internal/domain/comment"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/models"
)

type userRepoStub struct {
	getUserByUsernameFn     func(ctx context.Context, username string) (*domainuser.Profile, error)
	getUserByIDFn           func(ctx context.Context, id uint) (*domainuser.Profile, error)
	getSystemRoleFn         func(ctx context.Context, userID uint) (domainuser.SystemRole, error)
	updateProfileFn         func(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error)
	updatePrivacySettingsFn func(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error)
	getUserPostsFn          func(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error)
	getUserPostsWithQueryFn func(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error)
	getUserCommentsFn       func(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error)
	getSavedPostsFn         func(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error)
	getUserOwnedCommunityFn func(ctx context.Context, username string) ([]domaincommunity.Community, error)
	updateLastActiveAtFn    func(ctx context.Context, userID uint) error
	savePostFn              func(ctx context.Context, userID, postID uint) error
	unsavePostFn            func(ctx context.Context, userID, postID uint) error
	isPostSavedFn           func(ctx context.Context, userID, postID uint) (bool, error)
	batchCheckPostsSavedFn  func(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error)
	addFollowFn             func(ctx context.Context, followerID, followingID uint) error
	removeFollowFn          func(ctx context.Context, followerID, followingID uint) error
	isFollowingFn           func(ctx context.Context, followerID, followingID uint) (bool, error)
	getFollowersFn          func(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error)
	getFollowingFn          func(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error)
	getFollowStatsFn        func(ctx context.Context, userID uint) (*domainuser.FollowStats, error)
	updateFollowCountsFn    func(ctx context.Context, userID uint) error
}

func (s *userRepoStub) CreateUser(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error) {
	return nil, nil
}
func (s *userRepoStub) GetUserByUsername(ctx context.Context, username string) (*domainuser.Profile, error) {
	return s.getUserByUsernameFn(ctx, username)
}
func (s *userRepoStub) GetUserByID(ctx context.Context, id uint) (*domainuser.Profile, error) {
	return s.getUserByIDFn(ctx, id)
}
func (s *userRepoStub) GetSystemRole(ctx context.Context, userID uint) (domainuser.SystemRole, error) {
	return s.getSystemRoleFn(ctx, userID)
}
func (s *userRepoStub) UpdateProfile(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error) {
	return s.updateProfileFn(ctx, userID, updates)
}
func (s *userRepoStub) UpdatePrivacySettings(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error) {
	return s.updatePrivacySettingsFn(ctx, userID, req)
}
func (s *userRepoStub) GetUserPosts(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return s.getUserPostsFn(ctx, username, page, limit)
}
func (s *userRepoStub) GetUserPostsWithQuery(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error) {
	return s.getUserPostsWithQueryFn(ctx, username, page, limit, orderBy, orderDirection, search)
}
func (s *userRepoStub) GetUserComments(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error) {
	return s.getUserCommentsFn(ctx, username, page, limit)
}
func (s *userRepoStub) GetSavedPosts(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error) {
	return s.getSavedPostsFn(ctx, username, currentUserID, page, limit)
}
func (s *userRepoStub) GetUserOwnedCommunities(ctx context.Context, username string) ([]domaincommunity.Community, error) {
	return s.getUserOwnedCommunityFn(ctx, username)
}
func (s *userRepoStub) UpdateLastActiveAt(ctx context.Context, userID uint) error {
	return s.updateLastActiveAtFn(ctx, userID)
}
func (s *userRepoStub) SavePost(ctx context.Context, userID, postID uint) error {
	return s.savePostFn(ctx, userID, postID)
}
func (s *userRepoStub) UnsavePost(ctx context.Context, userID, postID uint) error {
	return s.unsavePostFn(ctx, userID, postID)
}
func (s *userRepoStub) IsPostSaved(ctx context.Context, userID, postID uint) (bool, error) {
	return s.isPostSavedFn(ctx, userID, postID)
}
func (s *userRepoStub) BatchCheckPostsSaved(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error) {
	return s.batchCheckPostsSavedFn(ctx, userID, postIDs)
}
func (s *userRepoStub) AddFollow(ctx context.Context, followerID, followingID uint) error {
	return s.addFollowFn(ctx, followerID, followingID)
}
func (s *userRepoStub) RemoveFollow(ctx context.Context, followerID, followingID uint) error {
	return s.removeFollowFn(ctx, followerID, followingID)
}
func (s *userRepoStub) GetFollowRecord(ctx context.Context, followerID, followingID uint) (*models.Follow, error) {
	return nil, nil
}
func (s *userRepoStub) IsFollowing(ctx context.Context, followerID, followingID uint) (bool, error) {
	return s.isFollowingFn(ctx, followerID, followingID)
}
func (s *userRepoStub) GetFollowers(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	return s.getFollowersFn(ctx, username, page, limit)
}
func (s *userRepoStub) GetFollowing(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	return s.getFollowingFn(ctx, username, page, limit)
}
func (s *userRepoStub) GetFollowStats(ctx context.Context, userID uint) (*domainuser.FollowStats, error) {
	return s.getFollowStatsFn(ctx, userID)
}
func (s *userRepoStub) UpdateFollowCounts(ctx context.Context, userID uint) error {
	return s.updateFollowCountsFn(ctx, userID)
}

func defaultUserRepoStub() *userRepoStub {
	return &userRepoStub{
		getUserByUsernameFn: func(ctx context.Context, username string) (*domainuser.Profile, error) {
			return &domainuser.Profile{Username: username}, nil
		},
		getUserByIDFn: func(ctx context.Context, id uint) (*domainuser.Profile, error) {
			return &domainuser.Profile{ID: id, Karma: 10}, nil
		},
		getSystemRoleFn: func(ctx context.Context, userID uint) (domainuser.SystemRole, error) {
			return domainuser.SystemRoleUser, nil
		},
		updateProfileFn: func(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error) {
			return &domainuser.Profile{ID: userID}, nil
		},
		updatePrivacySettingsFn: func(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error) {
			return &domainuser.Profile{ID: userID}, nil
		},
		getUserPostsFn: func(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error) {
			return []domainpost.ListItem{{ID: 1}}, 1, nil
		},
		getUserPostsWithQueryFn: func(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error) {
			return []domainpost.ListItem{{ID: 2}}, 1, nil
		},
		getUserCommentsFn: func(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error) {
			return []domaincomment.View{{ID: 3}}, 1, nil
		},
		getSavedPostsFn: func(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error) {
			return []domainpost.ListItem{{ID: 4}}, 1, nil
		},
		getUserOwnedCommunityFn: func(ctx context.Context, username string) ([]domaincommunity.Community, error) {
			return []domaincommunity.Community{{ID: 5}}, nil
		},
		updateLastActiveAtFn: func(ctx context.Context, userID uint) error { return nil },
		savePostFn:           func(ctx context.Context, userID, postID uint) error { return nil },
		unsavePostFn:         func(ctx context.Context, userID, postID uint) error { return nil },
		isPostSavedFn: func(ctx context.Context, userID, postID uint) (bool, error) {
			return true, nil
		},
		batchCheckPostsSavedFn: func(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error) {
			return map[uint]bool{1: true}, nil
		},
		addFollowFn: func(ctx context.Context, followerID, followingID uint) error { return nil },
		removeFollowFn: func(ctx context.Context, followerID, followingID uint) error {
			return nil
		},
		isFollowingFn: func(ctx context.Context, followerID, followingID uint) (bool, error) {
			return false, nil
		},
		getFollowersFn: func(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
			return []domainuser.Summary{{ID: 1}}, 1, nil
		},
		getFollowingFn: func(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
			return []domainuser.Summary{{ID: 2}}, 1, nil
		},
		getFollowStatsFn: func(ctx context.Context, userID uint) (*domainuser.FollowStats, error) {
			return &domainuser.FollowStats{UserID: userID}, nil
		},
		updateFollowCountsFn: func(ctx context.Context, userID uint) error { return nil },
	}
}

func TestIsSystemAdmin(t *testing.T) {
	repo := defaultUserRepoStub()
	svc := NewService(repo)

	isAdmin, err := svc.IsSystemAdmin(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if isAdmin {
		t.Fatalf("expected non-admin")
	}

	repo.getSystemRoleFn = func(ctx context.Context, userID uint) (domainuser.SystemRole, error) {
		return domainuser.SystemRoleAdmin, nil
	}
	isAdmin, err = svc.IsSystemAdmin(context.Background(), 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !isAdmin {
		t.Fatalf("expected admin")
	}
}

func TestIsSystemAdmin_PropagatesError(t *testing.T) {
	repo := defaultUserRepoStub()
	repo.getSystemRoleFn = func(ctx context.Context, userID uint) (domainuser.SystemRole, error) {
		return "", errors.New("db error")
	}
	svc := NewService(repo)

	_, err := svc.IsSystemAdmin(context.Background(), 1)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestFollowUser(t *testing.T) {
	repo := defaultUserRepoStub()
	svc := NewService(repo)
	ctx := context.Background()

	calls := 0
	repo.addFollowFn = func(ctx context.Context, followerID, followingID uint) error {
		calls++
		return nil
	}

	if err := svc.FollowUser(ctx, 1, 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestFollowUser_ErrorScenarios(t *testing.T) {
	repo := defaultUserRepoStub()
	svc := NewService(repo)
	ctx := context.Background()

	if err := svc.FollowUser(ctx, 1, 1); err == nil {
		t.Fatalf("expected self-follow validation error")
	}

	repo.addFollowFn = func(ctx context.Context, followerID, followingID uint) error {
		return errors.New("duplicate follow")
	}
	if err := svc.FollowUser(ctx, 1, 2); err == nil {
		t.Fatalf("expected duplicate follow error")
	}

	repo.addFollowFn = func(ctx context.Context, followerID, followingID uint) error {
		return errors.New("insert failed")
	}
	if err := svc.FollowUser(ctx, 1, 2); err == nil {
		t.Fatalf("expected add follow error")
	}
}

func TestUnfollowUser(t *testing.T) {
	repo := defaultUserRepoStub()
	svc := NewService(repo)
	ctx := context.Background()

	calls := 0
	repo.removeFollowFn = func(ctx context.Context, followerID, followingID uint) error {
		calls++
		return nil
	}

	if err := svc.UnfollowUser(ctx, 1, 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if calls != 1 {
		t.Fatalf("expected 1 call, got %d", calls)
	}
}

func TestUnfollowUser_ErrorScenarios(t *testing.T) {
	repo := defaultUserRepoStub()
	svc := NewService(repo)
	ctx := context.Background()

	if err := svc.UnfollowUser(ctx, 1, 1); err == nil {
		t.Fatalf("expected self-unfollow validation error")
	}

	repo.removeFollowFn = func(ctx context.Context, followerID, followingID uint) error {
		return errors.New("not followed")
	}
	if err := svc.UnfollowUser(ctx, 1, 2); err == nil {
		t.Fatalf("expected not-following error")
	}

	repo.removeFollowFn = func(ctx context.Context, followerID, followingID uint) error {
		return errors.New("delete failed")
	}
	if err := svc.UnfollowUser(ctx, 1, 2); err == nil {
		t.Fatalf("expected remove follow error")
	}
}

func TestPassThroughMethods(t *testing.T) {
	repo := defaultUserRepoStub()
	svc := NewService(repo)
	ctx := context.Background()

	if _, err := svc.GetUserByUsername(ctx, "alice"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetUserByID(ctx, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.UpdateProfile(ctx, 1, map[string]interface{}{"bio": "x"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.UpdatePrivacySettings(ctx, 1, &domainuser.PrivacySettingsUpdate{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetUserPosts(ctx, "alice", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetUserPostsWithQuery(ctx, "alice", 1, 10, "created_at", "desc", "go"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetUserComments(ctx, "alice", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetSavedPosts(ctx, "alice", 1, 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetUserOwnedCommunities(ctx, "alice"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UpdateLastActiveAt(ctx, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.SavePost(ctx, 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UnsavePost(ctx, 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.IsPostSaved(ctx, 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.BatchCheckPostsSaved(ctx, 1, []uint{1, 2}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.IsFollowing(ctx, 1, 2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetFollowers(ctx, "alice", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetFollowing(ctx, "alice", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetFollowStats(ctx, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UpdateFollowCounts(ctx, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
