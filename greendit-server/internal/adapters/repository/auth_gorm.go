// Package repository 认证仓储实现
package repository

import (
	"context"
	"errors"
	"sync/atomic"

	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/infra/auth"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"
	"strconv"
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	defaultRefreshTokenCleanupInterval = 10 * time.Minute
	defaultRefreshTokenCleanupTimeout  = 15 * time.Second
)

// authRepository 认证仓储的具体实现
type authRepository struct {
	db         *gorm.DB
	cache      cache.CacheService
	keyBuilder *cache.CacheKeyBuilder
	dummyHash  []byte

	refreshTokenCleanupInterval time.Duration
	refreshTokenCleanupTimeout  time.Duration
	lastCleanupUnixNano         int64
	cleanupInFlight             uint32
}

// toDomainPrivacySettings 将数据库模型的隐私设置转换为领域层隐私设置
func toDomainPrivacySettings(settings models.PrivacySettings) domainuser.PrivacySettings {
	return domainuser.PrivacySettings{
		IsProfilePublic:  settings.IsProfilePublic,
		ShowBio:          settings.ShowBio,
		ShowOnlineStatus: settings.ShowOnlineStatus,
		ShowEmail:        settings.ShowEmail,
		ShowCreatedAt:    settings.ShowCreatedAt,

		ShowAge:        settings.ShowAge,
		ShowGender:     settings.ShowGender,
		ShowAddress:    settings.ShowAddress,
		ShowBirthday:   settings.ShowBirthday,
		ShowWebsite:    settings.ShowWebsite,
		ShowOccupation: settings.ShowOccupation,
		ShowInterests:  settings.ShowInterests,

		IsPostsPublic:      settings.IsPostsPublic,
		IsCommentsPublic:   settings.IsCommentsPublic,
		IsSavedPostsPublic: settings.IsSavedPostsPublic,

		IsVoteHistoryPublic:  settings.IsVoteHistoryPublic,
		AllowPrivateMessages: settings.AllowPrivateMessages,
	}
}

// toDomainUser 将数据库用户模型转换为领域层用户对象
func toDomainUser(user *models.User) *domainuser.User {
	if user == nil {
		return nil
	}
	return &domainuser.User{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email,
		Avatar:       user.Avatar,
		Bio:          user.Bio,
		Karma:        user.Karma,
		OnlineStatus: user.OnlineStatus,
		SystemRole:   domainuser.NormalizeSystemRole(user.SystemRole),
		CreatedAt:    user.CreatedAt,

		Age:        user.Age,
		Gender:     user.Gender,
		Address:    user.Address,
		Birthday:   user.Birthday,
		Website:    user.Website,
		Occupation: user.Occupation,
		Interests:  user.Interests,

		PrivacySettings: toDomainPrivacySettings(user.PrivacySettings),
		FollowersCount:  user.FollowersCount,
		FollowingCount:  user.FollowingCount,
	}
}

// toDomainUserProfile 将数据库用户模型转换为领域层用户Profile
func toDomainUserProfile(user *models.User) *domainuser.Profile {
	domainUser := toDomainUser(user)
	if domainUser == nil {
		return nil
	}
	return domainUser.Profile()
}

// NewAuthRepository 创建新的认证仓储实例
func NewAuthRepository(db *gorm.DB, cacheService cache.CacheService) ports.AuthRepository {
	// 生成虚拟哈希用于防御计时攻击
	// 使用默认 cost 以匹配真实密码哈希的耗时
	dummyHash, _ := bcrypt.GenerateFromPassword([]byte("dummy"), bcrypt.DefaultCost)

	return &authRepository{
		db:         db,
		cache:      cacheService,
		keyBuilder: cache.NewCacheKeyBuilder("greendit"),
		dummyHash:  dummyHash,

		refreshTokenCleanupInterval: defaultRefreshTokenCleanupInterval,
		refreshTokenCleanupTimeout:  defaultRefreshTokenCleanupTimeout,
		// 初始化为当前时间，避免服务启动后的第一批登录立即触发清理热点。
		lastCleanupUnixNano: time.Now().UnixNano(),
	}
}

// StoreRefreshToken 存储Refresh Token到数据库
func (s *authRepository) StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error {
	db := s.db.WithContext(ctx)
	tokenHash := auth.HashToken(refreshToken)

	refreshTokenRecord := &models.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}

	// 存储新的token
	if err := db.Create(refreshTokenRecord).Error; err != nil {
		serviceErr := newInternalError("存储refresh token失败", err).WithContext("store_refresh_token", userID, 0)
		serviceErr.LogError()
		return serviceErr
	}

	// 清理任务异步低频触发，避免把全局过期 token 清理放在登录关键路径。
	s.maybeRunRefreshTokenCleanupAsync()

	return nil
}

func (s *authRepository) maybeRunRefreshTokenCleanupAsync() {
	interval := s.refreshTokenCleanupInterval
	if interval <= 0 {
		return
	}

	nowUnixNano := time.Now().UnixNano()
	last := atomic.LoadInt64(&s.lastCleanupUnixNano)
	if nowUnixNano-last < interval.Nanoseconds() {
		return
	}
	if !atomic.CompareAndSwapInt64(&s.lastCleanupUnixNano, last, nowUnixNano) {
		return
	}
	if !atomic.CompareAndSwapUint32(&s.cleanupInFlight, 0, 1) {
		return
	}

	go func() {
		defer atomic.StoreUint32(&s.cleanupInFlight, 0)

		ctx, cancel := context.WithTimeout(contextOrBackground(nil), s.refreshTokenCleanupTimeout)
		defer cancel()

		if err := s.cleanupExpiredRefreshTokens(ctx); err != nil {
			logger.Warn("Failed to cleanup expired refresh tokens asynchronously", zap.Error(err))
		}
	}()
}

func (s *authRepository) cleanupExpiredRefreshTokens(ctx context.Context) error {
	return s.db.WithContext(ctx).Where("expires_at < ?", time.Now()).Delete(&models.RefreshToken{}).Error
}

// CheckUserExists 检查用户名或邮箱是否已存在
func (s *authRepository) CheckUserExists(ctx context.Context, username, email string) (bool, bool, error) {
	db := s.db.WithContext(ctx)
	var user models.User
	if err := db.Where("username = ? OR email = ?", username, email).First(&user).Error; err == nil {
		return true, user.Username == username, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, false, err
	}
	return false, false, nil
}

// Login 用户登录
func (s *authRepository) Login(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error) {
	db := s.db.WithContext(ctx)
	var user *models.User
	var err error

	// 查找User（支持User名或邮箱登录）
	user = &models.User{}
	if err = db.Where("username = ? OR email = ?", input.Username, input.Username).First(user).Error; err != nil {
		// 计时攻击防御：
		// 执行一次虚拟密码校验，确保无论用户是否存在，响应时间大致相同，
		// 防止攻击者通过响应耗时差异枚举有效用户名。
		bcrypt.CompareHashAndPassword(s.dummyHash, []byte(input.Password))

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newUnauthorizedError("用户名或密码错误")
		}
		serviceErr := newInternalError("查询用户时发生错误", err).WithContext("login", 0, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 检查User是否被禁用
	if user.IsBanned {
		return nil, newForbiddenError("用户账户已被禁用")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return nil, newUnauthorizedError("用户名或密码错误")
	}

	// 更新Online状态
	db.Model(&user).Update("online_status", true)

	// 清除密码字段返回
	return toDomainUserProfile(user), nil
}

// GetProfile 获取用户个人信息
func (s *authRepository) GetProfile(ctx context.Context, userID uint) (*domainuser.Profile, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	cacheKey := s.keyBuilder.Build(cache.UserProfileKey, strconv.Itoa(int(userID)))

	// 尝试从缓存获取
	var user models.User
	if s.cache != nil {
		err := s.cache.Get(ctx, cacheKey, &user)
		if err == nil {
			logger.Debug("User profile found in cache for GetProfile", zap.Uint("user_id", userID))
			user.Password = ""
			return toDomainUserProfile(&user), nil
		}
	}

	// 从数据库查询
	dbUser, err := validateUserExists(db, userID)
	if err != nil {
		return nil, err
	}

	// 缓存User信息
	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, dbUser, ttlUserProfile); err != nil {
			logger.Warn("Failed to cache user profile in GetProfile", zap.Error(err), zap.Uint("user_id", userID))
		}
	}

	// 清除密码字段
	dbUser.Password = ""
	return toDomainUserProfile(dbUser), nil
}

// RevokeToken 撤销token（添加到黑名单）
func (s *authRepository) RevokeToken(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	if s.cache == nil {
		serviceErr := newInternalError("缓存服务不可用", nil).WithContext("revoke_token", 0, 0)
		serviceErr.LogError()
		return serviceErr
	}

	ctx = contextOrBackground(ctx)
	cacheKey := s.keyBuilder.Build(cache.TokenBlacklistKey, tokenHash)

	// 计算TTL - token剩余有效期
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		// token已过期，无需加入黑名单
		return nil
	}

	// 将token加入黑名单
	if err := s.cache.Set(ctx, cacheKey, "revoked", ttl); err != nil {
		serviceErr := newInternalError("添加token到黑名单失败", err).WithContext("revoke_token", 0, 0)
		serviceErr.LogError()
		return serviceErr
	}

	return nil
}

// IsTokenRevoked 检查token是否被撤销
func (s *authRepository) IsTokenRevoked(ctx context.Context, tokenHash string) bool {
	if s.cache == nil {
		return false
	}

	ctx = contextOrBackground(ctx)
	cacheKey := s.keyBuilder.Build(cache.TokenBlacklistKey, tokenHash)

	return s.cache.Exists(ctx, cacheKey)
}

// ValidateUser 验证用户凭据（用于JWT中间件）
func (s *authRepository) ValidateUser(ctx context.Context, username, password string) (*domainuser.Profile, error) {
	ctx = contextOrBackground(ctx)
	return s.Login(ctx, domainuser.LoginInput{Username: username, Password: password})
}

// RefreshToken 刷新访问令牌（带刷新令牌轮换）
func (s *authRepository) RefreshToken(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*auth.TokenPair, error) {
	db := s.db.WithContext(ctx)
	// 验证Refresh Token
	claims, err := auth.ValidateRefreshToken(refreshToken, secret)
	if err != nil {
		return nil, newUnauthorizedError("无效的刷新令牌")
	}

	// 检查Refresh Token是否存在于数据库中且有效
	tokenHash := auth.HashToken(refreshToken)
	var storedToken models.RefreshToken
	if err := db.Where("token_hash = ? AND user_id = ? AND expires_at > ? AND is_revoked = ?", tokenHash, claims.UserID, time.Now(), false).First(&storedToken).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newUnauthorizedError("刷新令牌不存在、已过期或已撤销")
		}
		serviceErr := newInternalError("验证刷新令牌失败", err).WithContext("refresh_token", claims.UserID, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 检查User是否存在
	user, err := validateUserExists(db, claims.UserID)
	if err != nil {
		return nil, err
	}

	// 检查User是否被禁用
	if user.IsBanned {
		return nil, newForbiddenError("用户账户已被禁用")
	}

	// 生成新的Access/Refresh Token
	tokenPair, err := auth.GenerateTokenPair(user.ID, user.Username, secret, accessExpireHours, refreshExpireDays)
	if err != nil {
		serviceErr := newInternalError("生成访问令牌失败", err).WithContext("refresh_token", user.ID, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}

	newExpiresAt := time.Now().AddDate(0, 0, refreshExpireDays)

	// 使用事务保证“撤销旧refresh + 创建新refresh”原子性
	if err := db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Model(&models.RefreshToken{}).Where("id = ?", storedToken.ID).Updates(map[string]interface{}{
			"is_revoked":   true,
			"last_used_at": now,
			"use_count":    gorm.Expr("use_count + ?", 1),
			"updated_at":   now,
		}).Error; err != nil {
			serviceErr := newInternalError("撤销旧刷新令牌失败", err).WithContext("refresh_token", user.ID, 0)
			serviceErr.LogError()
			return serviceErr
		}

		newRecord := &models.RefreshToken{
			UserID:    user.ID,
			TokenHash: auth.HashToken(tokenPair.RefreshToken),
			ExpiresAt: newExpiresAt,
		}
		if err := tx.Create(newRecord).Error; err != nil {
			serviceErr := newInternalError("存储新的刷新令牌失败", err).WithContext("refresh_token", user.ID, 0)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return tokenPair, nil
}
