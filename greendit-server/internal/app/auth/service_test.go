package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	domaincommunity "greendit-server/internal/domain/community"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/errx"
	infraauth "greendit-server/internal/infra/auth"
	"greendit-server/internal/ports"
)

type authRepoStub struct {
	checkUserExistsFn func(ctx context.Context, username, email string) (bool, bool, error)
	loginFn           func(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error)
	getProfileFn      func(ctx context.Context, userID uint) (*domainuser.Profile, error)
	validateUserFn    func(ctx context.Context, username, password string) (*domainuser.Profile, error)
	refreshTokenFn    func(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*infraauth.TokenPair, error)
	storeRefreshToken func(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error
	revokeTokenFn     func(ctx context.Context, tokenHash string, expiresAt time.Time) error
	isTokenRevokedFn  func(ctx context.Context, tokenHash string) bool
}

func (s *authRepoStub) CheckUserExists(ctx context.Context, username, email string) (bool, bool, error) {
	return s.checkUserExistsFn(ctx, username, email)
}
func (s *authRepoStub) Login(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error) {
	return s.loginFn(ctx, input)
}
func (s *authRepoStub) GetProfile(ctx context.Context, userID uint) (*domainuser.Profile, error) {
	return s.getProfileFn(ctx, userID)
}
func (s *authRepoStub) ValidateUser(ctx context.Context, username, password string) (*domainuser.Profile, error) {
	return s.validateUserFn(ctx, username, password)
}
func (s *authRepoStub) RefreshToken(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*infraauth.TokenPair, error) {
	return s.refreshTokenFn(ctx, refreshToken, accessExpireHours, refreshExpireDays, secret)
}
func (s *authRepoStub) StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error {
	return s.storeRefreshToken(ctx, userID, refreshToken, expiresAt)
}
func (s *authRepoStub) RevokeToken(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	return s.revokeTokenFn(ctx, tokenHash, expiresAt)
}
func (s *authRepoStub) IsTokenRevoked(ctx context.Context, tokenHash string) bool {
	return s.isTokenRevokedFn(ctx, tokenHash)
}

type userRepoForAuthStub struct {
	ports.UserRepository
	createUserFn         func(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error)
	updateFollowCountsFn func(ctx context.Context, userID uint) error
}

func (s *userRepoForAuthStub) CreateUser(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error) {
	return s.createUserFn(ctx, input, hashedPassword)
}
func (s *userRepoForAuthStub) UpdateFollowCounts(ctx context.Context, userID uint) error {
	if s.updateFollowCountsFn != nil {
		return s.updateFollowCountsFn(ctx, userID)
	}
	return nil
}

type communityRepoForAuthStub struct {
	ports.CommunityRepository
	createCommunityFn         func(ctx context.Context, input domaincommunity.CreateInput) (uint, error)
	subscribeCommunityFn      func(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error
	updateSubscriptionCountFn func(ctx context.Context, communityID uint) error
}

func (s *communityRepoForAuthStub) CreateCommunity(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
	return s.createCommunityFn(ctx, input)
}
func (s *communityRepoForAuthStub) SubscribeCommunity(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
	if s.subscribeCommunityFn != nil {
		return s.subscribeCommunityFn(ctx, userID, communityName, notificationEnabled)
	}
	return nil
}
func (s *communityRepoForAuthStub) UpdateSubscriptionCounts(ctx context.Context, communityID uint) error {
	if s.updateSubscriptionCountFn != nil {
		return s.updateSubscriptionCountFn(ctx, communityID)
	}
	return nil
}

func TestRegister(t *testing.T) {
	authRepo := &authRepoStub{
		checkUserExistsFn: func(ctx context.Context, username, email string) (bool, bool, error) {
			return false, false, nil
		},
		loginFn:        func(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error) { return nil, nil },
		getProfileFn:   func(ctx context.Context, userID uint) (*domainuser.Profile, error) { return nil, nil },
		validateUserFn: func(ctx context.Context, username, password string) (*domainuser.Profile, error) { return nil, nil },
		refreshTokenFn: func(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*infraauth.TokenPair, error) {
			return nil, nil
		},
		storeRefreshToken: func(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error {
			return nil
		},
		revokeTokenFn:    func(ctx context.Context, tokenHash string, expiresAt time.Time) error { return nil },
		isTokenRevokedFn: func(ctx context.Context, tokenHash string) bool { return false },
	}

	var hashedCaptured string
	userRepo := &userRepoForAuthStub{
		createUserFn: func(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error) {
			hashedCaptured = hashedPassword
			return &domainuser.Profile{ID: 1, Username: input.Username}, nil
		},
	}
	communityRepo := &communityRepoForAuthStub{
		createCommunityFn: func(ctx context.Context, input domaincommunity.CreateInput) (uint, error) { return 1, nil },
	}
	svc := NewService(authRepo, userRepo, communityRepo)

	profile, err := svc.Register(context.Background(), domainuser.RegisterInput{
		Username: "testuser",
		Email:    "test@example.com",
		Password: "Password123!",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profile == nil || profile.ID != 1 {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if hashedCaptured == "" || hashedCaptured == "Password123!" {
		t.Fatalf("password was not hashed")
	}
}

func TestRegister_Errors(t *testing.T) {
	userRepo := &userRepoForAuthStub{createUserFn: func(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error) {
		return nil, nil
	}}
	communityRepo := &communityRepoForAuthStub{createCommunityFn: func(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
		return 1, nil
	}}

	svcDuplicateUsername := NewService(&authRepoStub{
		checkUserExistsFn: func(ctx context.Context, username, email string) (bool, bool, error) { return true, true, nil },
	}, userRepo, communityRepo)
	if _, err := svcDuplicateUsername.Register(context.Background(), domainuser.RegisterInput{
		Username: "testuser", Email: "test@example.com", Password: "Password123!",
	}); err == nil {
		t.Fatalf("expected duplicate username error")
	} else if serviceErr, ok := errx.AsServiceError(err); !ok || serviceErr.Code != errx.ErrCodeDuplicate {
		t.Fatalf("expected duplicate service error, got: %v", err)
	}

	svcDuplicateEmail := NewService(&authRepoStub{
		checkUserExistsFn: func(ctx context.Context, username, email string) (bool, bool, error) { return true, false, nil },
	}, userRepo, communityRepo)
	if _, err := svcDuplicateEmail.Register(context.Background(), domainuser.RegisterInput{
		Username: "testuser", Email: "test@example.com", Password: "Password123!",
	}); err == nil {
		t.Fatalf("expected duplicate email error")
	} else if serviceErr, ok := errx.AsServiceError(err); !ok || serviceErr.Code != errx.ErrCodeDuplicate {
		t.Fatalf("expected duplicate service error, got: %v", err)
	}

	svcCheckErr := NewService(&authRepoStub{
		checkUserExistsFn: func(ctx context.Context, username, email string) (bool, bool, error) {
			return false, false, errors.New("check failed")
		},
	}, userRepo, communityRepo)
	if _, err := svcCheckErr.Register(context.Background(), domainuser.RegisterInput{
		Username: "testuser", Email: "test@example.com", Password: "Password123!",
	}); err == nil {
		t.Fatalf("expected check exists error")
	}

	svcCreateErr := NewService(&authRepoStub{
		checkUserExistsFn: func(ctx context.Context, username, email string) (bool, bool, error) { return false, false, nil },
	}, &userRepoForAuthStub{
		createUserFn: func(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error) {
			return nil, errors.New("create failed")
		},
	}, communityRepo)
	if _, err := svcCreateErr.Register(context.Background(), domainuser.RegisterInput{
		Username: "testuser", Email: "test@example.com", Password: "Password123!",
	}); err == nil {
		t.Fatalf("expected create user error")
	}
}

func TestAuthService_PassThroughAndValidation(t *testing.T) {
	authRepo := &authRepoStub{
		checkUserExistsFn: func(ctx context.Context, username, email string) (bool, bool, error) {
			return false, false, nil
		},
		loginFn: func(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error) {
			return &domainuser.Profile{Username: input.Username}, nil
		},
		getProfileFn: func(ctx context.Context, userID uint) (*domainuser.Profile, error) {
			return &domainuser.Profile{ID: userID}, nil
		},
		validateUserFn: func(ctx context.Context, username, password string) (*domainuser.Profile, error) {
			return &domainuser.Profile{Username: username}, nil
		},
		refreshTokenFn: func(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*infraauth.TokenPair, error) {
			return &infraauth.TokenPair{AccessToken: "a", RefreshToken: "r"}, nil
		},
		storeRefreshToken: func(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error {
			return nil
		},
		revokeTokenFn: func(ctx context.Context, tokenHash string, expiresAt time.Time) error {
			return nil
		},
		isTokenRevokedFn: func(ctx context.Context, tokenHash string) bool {
			return true
		},
	}
	svc := NewService(authRepo, &userRepoForAuthStub{}, &communityRepoForAuthStub{})

	if _, err := svc.Login(context.Background(), domainuser.LoginInput{Username: "", Password: "x"}); err == nil {
		t.Fatalf("expected login validation error")
	}
	if _, err := svc.Login(context.Background(), domainuser.LoginInput{Username: "u", Password: "p"}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetProfile(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.ValidateUser(context.Background(), "u", "p"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.RefreshToken(context.Background(), "r", 1, 1, []byte("secret")); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.StoreRefreshToken(context.Background(), 1, "r", time.Now()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.RevokeToken(context.Background(), "h", time.Now()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !svc.IsTokenRevoked(context.Background(), "h") {
		t.Fatalf("expected token revoked")
	}
}
