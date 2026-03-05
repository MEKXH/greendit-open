// Package auth 提供认证相关的应用层服务（当前为仓储适配器的薄封装）
package auth

import (
	"context"
	"fmt"
	"time"

	"greendit-server/internal/asyncx"
	domaincommunity "greendit-server/internal/domain/community"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/errx"
	"greendit-server/internal/infra/auth"
	"greendit-server/internal/ports"

	"golang.org/x/crypto/bcrypt"
)

// service 是认证模块的应用层服务实现
type service struct {
	repo          ports.AuthRepository
	userRepo      ports.UserRepository
	communityRepo ports.CommunityRepository
}

// NewService 创建新的认证应用层服务
func NewService(repo ports.AuthRepository, userRepo ports.UserRepository, communityRepo ports.CommunityRepository) Service {
	return &service{
		repo:          repo,
		userRepo:      userRepo,
		communityRepo: communityRepo,
	}
}

// Register 注册新用户校验输入 → 检查用户名/邮箱重复 → 加密密码 → 创建用户 → 异步创建默认社区
func (s *service) Register(ctx context.Context, input domainuser.RegisterInput) (*domainuser.Profile, error) {
	if err := validateRegisterInput(input); err != nil {
		return nil, err
	}

	exists, isUsername, err := s.repo.CheckUserExists(ctx, input.Username, input.Email)
	if err != nil {
		return nil, errx.NewInternalErrorWithDetails("检查用户是否存在失败", err)
	}
	if exists {
		if isUsername {
			return nil, errx.NewDuplicateError("用户名已存在")
		}
		return nil, errx.NewDuplicateError("邮箱已被注册")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errx.NewInternalErrorWithDetails("密码加密失败", err)
	}

	profile, err := s.userRepo.CreateUser(ctx, input, string(hashedPassword))
	if err != nil {
		return nil, err
	}

	go func(parent context.Context, userID uint, username string) {
		asyncCtx, cancel := deriveAsyncTaskContext(parent, 5*time.Second)
		defer cancel()
		s.setupDefaultCommunity(asyncCtx, userID, username)
	}(ctx, profile.ID, profile.Username)

	return profile, nil
}

// deriveAsyncTaskContext 从父上下文派生带超时的异步任务上下文
func deriveAsyncTaskContext(parent context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	return asyncx.DeriveTaskContext(parent, timeout)
}

// setupDefaultCommunity 为新注册用户创建默认个人社区并自动订阅
func (s *service) setupDefaultCommunity(ctx context.Context, userID uint, username string) {
	communityInput := domaincommunity.CreateInput{
		Name:        fmt.Sprintf("%s-%d", username, userID),
		Title:       fmt.Sprintf("%s的个人社区", username),
		Description: fmt.Sprintf("用户%s的个人社区", username),
		OwnerID:     userID,
		IsPrivate:   true,
	}

	communityID, err := s.communityRepo.CreateCommunity(ctx, communityInput)
	if err == nil {
		s.communityRepo.SubscribeCommunity(ctx, userID, communityInput.Name, true)
		s.communityRepo.UpdateSubscriptionCounts(ctx, communityID)
		s.userRepo.UpdateFollowCounts(ctx, userID)
	}
}

// Login 用户登录，校验输入后委派仓储层完成认证
func (s *service) Login(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error) {
	if err := validateLoginInput(input); err != nil {
		return nil, err
	}
	return s.repo.Login(ctx, input)
}

// GetProfile 根据用户 ID 获取用户资料
func (s *service) GetProfile(ctx context.Context, userID uint) (*domainuser.Profile, error) {
	return s.repo.GetProfile(ctx, userID)
}

// ValidateUser 校验用户名和密码，返回用户资料
func (s *service) ValidateUser(ctx context.Context, username, password string) (*domainuser.Profile, error) {
	return s.repo.ValidateUser(ctx, username, password)
}

// RefreshToken 使用刷新令牌换取新的令牌对
func (s *service) RefreshToken(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*auth.TokenPair, error) {
	return s.repo.RefreshToken(ctx, refreshToken, accessExpireHours, refreshExpireDays, secret)
}

// StoreRefreshToken 持久化刷新令牌
func (s *service) StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error {
	return s.repo.StoreRefreshToken(ctx, userID, refreshToken, expiresAt)
}

// RevokeToken 吊销指定令牌
func (s *service) RevokeToken(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	return s.repo.RevokeToken(ctx, tokenHash, expiresAt)
}

// IsTokenRevoked 检查令牌是否已被吊销
func (s *service) IsTokenRevoked(ctx context.Context, tokenHash string) bool {
	return s.repo.IsTokenRevoked(ctx, tokenHash)
}
