package community

import (
	"context"
	"errors"
	"testing"
	"time"

	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/errx"
	"greendit-server/internal/ports"
)

type communityRepoStub struct {
	ports.CommunityRepository

	getCommunityByNameFn       func(ctx context.Context, name string) (*domaincommunity.Community, error)
	getCommunityByIDFn         func(ctx context.Context, id uint) (*domaincommunity.Community, error)
	getCommunitiesFn           func(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error)
	getAllCommunitiesFn        func(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error)
	updateCommunityFn          func(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error
	deleteCommunityFn          func(ctx context.Context, communityID uint, userID uint) error
	getCommunityPostsFn        func(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error)
	getUserSubscriptionsFn     func(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error)
	createCommunityFn          func(ctx context.Context, input domaincommunity.CreateInput) (uint, error)
	getCommunitiesWithQueryFn  func(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error)
	getCommunityPostsWithQuery func(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error)
	subscribeCommunityFn       func(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error
	unsubscribeCommunityFn     func(ctx context.Context, userID uint, communityName string) error
	isSubscribedFn             func(ctx context.Context, userID uint, communityName string) (bool, error)
	getSubscribersFn           func(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error)
	getSubscribersWithQueryFn  func(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error)
	updateSubscriptionFn       func(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error
	getSubscriptionStatsFn     func(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error)
	updateSubscriptionCountFn  func(ctx context.Context, communityID uint) error
}

func (s *communityRepoStub) GetCommunityByName(ctx context.Context, name string) (*domaincommunity.Community, error) {
	return s.getCommunityByNameFn(ctx, name)
}
func (s *communityRepoStub) GetCommunityByID(ctx context.Context, id uint) (*domaincommunity.Community, error) {
	return s.getCommunityByIDFn(ctx, id)
}
func (s *communityRepoStub) GetCommunities(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error) {
	return s.getCommunitiesFn(ctx, page, limit, userID)
}
func (s *communityRepoStub) GetAllCommunities(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error) {
	return s.getAllCommunitiesFn(ctx, page, limit)
}
func (s *communityRepoStub) CreateCommunity(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
	return s.createCommunityFn(ctx, input)
}
func (s *communityRepoStub) UpdateCommunity(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error {
	return s.updateCommunityFn(ctx, communityID, userID, updates)
}
func (s *communityRepoStub) DeleteCommunity(ctx context.Context, communityID uint, userID uint) error {
	return s.deleteCommunityFn(ctx, communityID, userID)
}
func (s *communityRepoStub) GetCommunityPosts(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return s.getCommunityPostsFn(ctx, communityID, sortBy, page, limit)
}
func (s *communityRepoStub) GetCommunitiesWithQuery(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error) {
	return s.getCommunitiesWithQueryFn(ctx, page, limit, orderBy, orderDirection, search, userID)
}
func (s *communityRepoStub) GetCommunityPostsWithQuery(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return s.getCommunityPostsWithQuery(ctx, communityID, sortBy, orderBy, orderDirection, search, page, limit)
}
func (s *communityRepoStub) SubscribeCommunity(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
	return s.subscribeCommunityFn(ctx, userID, communityName, notificationEnabled)
}
func (s *communityRepoStub) UnsubscribeCommunity(ctx context.Context, userID uint, communityName string) error {
	return s.unsubscribeCommunityFn(ctx, userID, communityName)
}
func (s *communityRepoStub) IsSubscribed(ctx context.Context, userID uint, communityName string) (bool, error) {
	return s.isSubscribedFn(ctx, userID, communityName)
}
func (s *communityRepoStub) GetSubscribers(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error) {
	return s.getSubscribersFn(ctx, communityName, page, limit)
}
func (s *communityRepoStub) GetSubscribersWithQuery(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error) {
	return s.getSubscribersWithQueryFn(ctx, communityName, page, limit, orderBy, orderDirection, search)
}
func (s *communityRepoStub) GetUserSubscriptions(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error) {
	return s.getUserSubscriptionsFn(ctx, userID, page, limit)
}
func (s *communityRepoStub) UpdateSubscriptionSettings(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error {
	return s.updateSubscriptionFn(ctx, userID, communityName, notificationEnabled, muteUntil)
}
func (s *communityRepoStub) GetSubscriptionStats(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error) {
	return s.getSubscriptionStatsFn(ctx, communityName)
}
func (s *communityRepoStub) UpdateSubscriptionCounts(ctx context.Context, communityID uint) error {
	return s.updateSubscriptionCountFn(ctx, communityID)
}

type userRepoStub struct {
	ports.UserRepository
	getUserByIDFn func(ctx context.Context, id uint) (*domainuser.Profile, error)
}

func (s *userRepoStub) GetUserByID(ctx context.Context, id uint) (*domainuser.Profile, error) {
	return s.getUserByIDFn(ctx, id)
}

func TestCreateCommunity_NormalizeAndCreate(t *testing.T) {
	repo := &communityRepoStub{
		getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
			if name != "golang" {
				t.Fatalf("expected normalized name golang, got %s", name)
			}
			return nil, errx.NewNotFoundError("not found")
		},
		createCommunityFn: func(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
			if input.Name != "golang" {
				t.Fatalf("expected normalized name golang, got %s", input.Name)
			}
			return 10, nil
		},
	}
	svc := NewService(repo, &userRepoStub{}).(*service)

	id, err := svc.CreateCommunity(context.Background(), domaincommunity.CreateInput{
		Name:    " GoLang ",
		Title:   "Go",
		OwnerID: 1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 10 {
		t.Fatalf("unexpected id: %d", id)
	}
}

func TestCreateCommunity_DuplicateAndLookupError(t *testing.T) {
	svcDup := NewService(&communityRepoStub{
		getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
			return &domaincommunity.Community{ID: 1, Name: name}, nil
		},
	}, &userRepoStub{}).(*service)
	if _, err := svcDup.CreateCommunity(context.Background(), domaincommunity.CreateInput{Name: "golang", Title: "Go", OwnerID: 1}); err == nil {
		t.Fatalf("expected duplicate error")
	}

	svcErr := NewService(&communityRepoStub{
		getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
			return nil, errors.New("db failed")
		},
	}, &userRepoStub{}).(*service)
	if _, err := svcErr.CreateCommunity(context.Background(), domaincommunity.CreateInput{Name: "golang", Title: "Go", OwnerID: 1}); err == nil {
		t.Fatalf("expected lookup error")
	}
}

func TestGetCommunityByName_NormalizesAndValidates(t *testing.T) {
	repo := &communityRepoStub{
		getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
			if name != "golang" {
				t.Fatalf("expected normalized name golang, got %s", name)
			}
			return &domaincommunity.Community{Name: name}, nil
		},
	}
	svc := NewService(repo, &userRepoStub{}).(*service)

	if _, err := svc.GetCommunityByName(context.Background(), " GoLang "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetCommunityByName(context.Background(), " a "); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestQueryNormalization(t *testing.T) {
	repo := &communityRepoStub{
		getCommunitiesWithQueryFn: func(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error) {
			if search != "go" {
				t.Fatalf("expected search go, got %s", search)
			}
			return []domaincommunity.Community{}, 0, nil
		},
		getCommunityPostsWithQuery: func(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error) {
			if search != "go" {
				t.Fatalf("expected search go, got %s", search)
			}
			return []domainpost.ListItem{}, 0, nil
		},
	}
	svc := NewService(repo, &userRepoStub{}).(*service)

	if _, _, err := svc.GetCommunitiesWithQuery(context.Background(), 1, 10, "created_at", "desc", " go ", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetCommunityPostsWithQuery(context.Background(), 1, "hot", "created_at", "desc", " go ", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSubscribeCommunity(t *testing.T) {
	repo := &communityRepoStub{
		getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
			return &domaincommunity.Community{Name: name, OwnerID: 1, IsPrivate: false}, nil
		},
		subscribeCommunityFn: func(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
			if communityName != "golang" {
				t.Fatalf("expected normalized name golang, got %s", communityName)
			}
			return nil
		},
	}
	userRepo := &userRepoStub{
		getUserByIDFn: func(ctx context.Context, id uint) (*domainuser.Profile, error) {
			return &domainuser.Profile{ID: id, Karma: 10}, nil
		},
	}
	svc := NewService(repo, userRepo).(*service)

	if err := svc.SubscribeCommunity(context.Background(), 2, " GoLang ", true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSubscribeCommunity_ValidationAndDomainErrors(t *testing.T) {
	userRepo := &userRepoStub{
		getUserByIDFn: func(ctx context.Context, id uint) (*domainuser.Profile, error) {
			return &domainuser.Profile{ID: id, Karma: -1}, nil
		},
	}
	svcInvalidName := NewService(&communityRepoStub{}, userRepo).(*service)
	if err := svcInvalidName.SubscribeCommunity(context.Background(), 1, "a", true); err == nil {
		t.Fatalf("expected name validation error")
	}

	svcPrivate := NewService(&communityRepoStub{
		getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
			return &domaincommunity.Community{Name: name, OwnerID: 1, IsPrivate: true}, nil
		},
	}, userRepo).(*service)
	if err := svcPrivate.SubscribeCommunity(context.Background(), 2, "golang", true); err == nil {
		t.Fatalf("expected private community validation error")
	}
}

func TestSubscriptionRelatedPassThrough(t *testing.T) {
	repo := &communityRepoStub{
		getCommunityByIDFn: func(ctx context.Context, id uint) (*domaincommunity.Community, error) {
			return &domaincommunity.Community{ID: id}, nil
		},
		getCommunitiesFn: func(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error) {
			return []domaincommunity.Community{{ID: 1}}, 1, nil
		},
		getAllCommunitiesFn: func(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error) {
			return []domaincommunity.Community{{ID: 2}}, 1, nil
		},
		updateCommunityFn: func(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error {
			if updates["title"] != "new-title" {
				t.Fatalf("expected cleaned title field")
			}
			return nil
		},
		deleteCommunityFn: func(ctx context.Context, communityID uint, userID uint) error { return nil },
		getCommunityPostsFn: func(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error) {
			return []domainpost.ListItem{{ID: 1}}, 1, nil
		},
		unsubscribeCommunityFn: func(ctx context.Context, userID uint, communityName string) error { return nil },
		isSubscribedFn:         func(ctx context.Context, userID uint, communityName string) (bool, error) { return true, nil },
		getSubscribersFn: func(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error) {
			return []domaincommunity.UserSummary{{ID: 1}}, 1, nil
		},
		getSubscribersWithQueryFn: func(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error) {
			if search != "go" {
				t.Fatalf("expected normalized search go, got %s", search)
			}
			return []domaincommunity.UserSummary{{ID: 2}}, 1, nil
		},
		updateSubscriptionFn: func(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error {
			return nil
		},
		getSubscriptionStatsFn: func(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error) {
			return &domaincommunity.SubscriptionStats{CommunityID: 1}, nil
		},
		updateSubscriptionCountFn: func(ctx context.Context, communityID uint) error { return nil },
		getUserSubscriptionsFn: func(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error) {
			return []domaincommunity.Community{{ID: 3}}, 1, nil
		},
	}
	svc := NewService(repo, &userRepoStub{}).(*service)

	if _, err := svc.GetCommunityByID(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetCommunities(context.Background(), 1, 10, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetAllCommunities(context.Background(), 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UpdateCommunity(context.Background(), 1, 1, map[string]interface{}{"title": "new-title"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.DeleteCommunity(context.Background(), 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetCommunityPosts(context.Background(), 1, "hot", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UnsubscribeCommunity(context.Background(), 1, "golang"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.IsSubscribed(context.Background(), 1, "golang"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetSubscribers(context.Background(), "golang", 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetSubscribersWithQuery(context.Background(), "golang", 1, 10, "karma", "desc", " go "); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UpdateSubscriptionSettings(context.Background(), 1, "golang", true, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetSubscriptionStats(context.Background(), "golang"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UpdateSubscriptionCounts(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetUserSubscriptions(context.Background(), 1, 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCreateAndUpdateCommunity_ValidationGuards(t *testing.T) {
	lookupCalled := false
	createCalled := false
	updateCalled := false

	repo := &communityRepoStub{
		getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
			lookupCalled = true
			return nil, nil
		},
		createCommunityFn: func(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
			createCalled = true
			return 1, nil
		},
		updateCommunityFn: func(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error {
			updateCalled = true
			return nil
		},
	}
	svc := NewService(repo, &userRepoStub{}).(*service)

	if _, err := svc.CreateCommunity(context.Background(), domaincommunity.CreateInput{
		Name:    "golang",
		Title:   "",
		OwnerID: 1,
	}); err == nil {
		t.Fatalf("expected create validation error")
	}
	if lookupCalled {
		t.Fatalf("lookup should not be called when create validation fails")
	}
	if createCalled {
		t.Fatalf("create should not be called when create validation fails")
	}

	if err := svc.UpdateCommunity(context.Background(), 1, 1, map[string]interface{}{"unknown": "v"}); err == nil {
		t.Fatalf("expected update validation error")
	}
	if updateCalled {
		t.Fatalf("update should not be called when update validation fails")
	}
}

func TestUpdateCommunity_RepoError(t *testing.T) {
	repo := &communityRepoStub{
		updateCommunityFn: func(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error {
			return errors.New("update failed")
		},
	}
	svc := NewService(repo, &userRepoStub{}).(*service)

	if err := svc.UpdateCommunity(context.Background(), 1, 2, map[string]interface{}{"title": "new-title"}); err == nil {
		t.Fatalf("expected repo update error")
	}
}

func TestSubscribeCommunity_ErrorPaths(t *testing.T) {
	t.Run("community lookup error", func(t *testing.T) {
		userLookupCalled := false
		repo := &communityRepoStub{
			getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
				if name != "golang" {
					t.Fatalf("expected normalized name golang, got %s", name)
				}
				return nil, errors.New("community lookup failed")
			},
			subscribeCommunityFn: func(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
				t.Fatalf("subscribe should not be called when community lookup fails")
				return nil
			},
		}
		userRepo := &userRepoStub{
			getUserByIDFn: func(ctx context.Context, id uint) (*domainuser.Profile, error) {
				userLookupCalled = true
				return &domainuser.Profile{ID: id, Karma: 10}, nil
			},
		}
		svc := NewService(repo, userRepo).(*service)

		if err := svc.SubscribeCommunity(context.Background(), 2, " GoLang ", true); err == nil {
			t.Fatalf("expected community lookup error")
		}
		if userLookupCalled {
			t.Fatalf("user lookup should not be called when community lookup fails")
		}
	})

	t.Run("user lookup error", func(t *testing.T) {
		subscribeCalled := false
		repo := &communityRepoStub{
			getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
				return &domaincommunity.Community{Name: name, OwnerID: 1}, nil
			},
			subscribeCommunityFn: func(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
				subscribeCalled = true
				return nil
			},
		}
		userRepo := &userRepoStub{
			getUserByIDFn: func(ctx context.Context, id uint) (*domainuser.Profile, error) {
				return nil, errors.New("user lookup failed")
			},
		}
		svc := NewService(repo, userRepo).(*service)

		if err := svc.SubscribeCommunity(context.Background(), 2, "golang", true); err == nil {
			t.Fatalf("expected user lookup error")
		}
		if subscribeCalled {
			t.Fatalf("subscribe should not be called when user lookup fails")
		}
	})

	t.Run("approval required with negative karma", func(t *testing.T) {
		subscribeCalled := false
		repo := &communityRepoStub{
			getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
				return &domaincommunity.Community{Name: name, OwnerID: 1, RequireApproval: true}, nil
			},
			subscribeCommunityFn: func(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
				subscribeCalled = true
				return nil
			},
		}
		userRepo := &userRepoStub{
			getUserByIDFn: func(ctx context.Context, id uint) (*domainuser.Profile, error) {
				return &domainuser.Profile{ID: id, Karma: -1}, nil
			},
		}
		svc := NewService(repo, userRepo).(*service)

		err := svc.SubscribeCommunity(context.Background(), 2, "golang", true)
		if err == nil {
			t.Fatalf("expected domain validation error for negative karma")
		}
		if subscribeCalled {
			t.Fatalf("subscribe should not be called when domain validation fails")
		}
	})

	t.Run("subscribe repository error", func(t *testing.T) {
		repo := &communityRepoStub{
			getCommunityByNameFn: func(ctx context.Context, name string) (*domaincommunity.Community, error) {
				return &domaincommunity.Community{Name: name, OwnerID: 1, IsPrivate: false}, nil
			},
			subscribeCommunityFn: func(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
				return errors.New("subscribe failed")
			},
		}
		userRepo := &userRepoStub{
			getUserByIDFn: func(ctx context.Context, id uint) (*domainuser.Profile, error) {
				return &domainuser.Profile{ID: id, Karma: 10}, nil
			},
		}
		svc := NewService(repo, userRepo).(*service)

		if err := svc.SubscribeCommunity(context.Background(), 2, "golang", true); err == nil {
			t.Fatalf("expected subscribe repo error")
		}
	})
}

func TestSubscriptionMethods_InvalidCommunityNameValidation(t *testing.T) {
	repo := &communityRepoStub{
		unsubscribeCommunityFn: func(ctx context.Context, userID uint, communityName string) error {
			t.Fatalf("unexpected unsubscribe repository call")
			return nil
		},
		isSubscribedFn: func(ctx context.Context, userID uint, communityName string) (bool, error) {
			t.Fatalf("unexpected isSubscribed repository call")
			return false, nil
		},
		getSubscribersFn: func(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error) {
			t.Fatalf("unexpected getSubscribers repository call")
			return nil, 0, nil
		},
		getSubscribersWithQueryFn: func(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error) {
			t.Fatalf("unexpected getSubscribersWithQuery repository call")
			return nil, 0, nil
		},
		updateSubscriptionFn: func(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error {
			t.Fatalf("unexpected updateSubscriptionSettings repository call")
			return nil
		},
		getSubscriptionStatsFn: func(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error) {
			t.Fatalf("unexpected getSubscriptionStats repository call")
			return nil, nil
		},
	}
	svc := NewService(repo, &userRepoStub{}).(*service)

	if err := svc.UnsubscribeCommunity(context.Background(), 1, " a "); err == nil {
		t.Fatalf("expected unsubscribe validation error")
	}
	if _, err := svc.IsSubscribed(context.Background(), 1, " a "); err == nil {
		t.Fatalf("expected isSubscribed validation error")
	}
	if _, _, err := svc.GetSubscribers(context.Background(), " a ", 1, 10); err == nil {
		t.Fatalf("expected getSubscribers validation error")
	}
	if _, _, err := svc.GetSubscribersWithQuery(context.Background(), " a ", 1, 10, "karma", "desc", "go"); err == nil {
		t.Fatalf("expected getSubscribersWithQuery validation error")
	}
	if err := svc.UpdateSubscriptionSettings(context.Background(), 1, " a ", true, nil); err == nil {
		t.Fatalf("expected updateSubscriptionSettings validation error")
	}
	if _, err := svc.GetSubscriptionStats(context.Background(), " a "); err == nil {
		t.Fatalf("expected getSubscriptionStats validation error")
	}
}
