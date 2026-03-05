// Package auth 提供认证相关的应用层服务与用例实现
package auth

import (
	"context"
	"time"

	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/infra/auth"
)

// Service 定义认证模块的应用层接口
type Service interface {
	// Register 注册新用户，返回用户资料
	Register(ctx context.Context, input domainuser.RegisterInput) (*domainuser.Profile, error)
	// Login 用户登录，返回用户资料
	Login(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error)
	// GetProfile 根据用户 ID 获取用户资料
	GetProfile(ctx context.Context, userID uint) (*domainuser.Profile, error)
	// ValidateUser 校验用户名和密码，返回用户资料
	ValidateUser(ctx context.Context, username, password string) (*domainuser.Profile, error)
	// RefreshToken 使用刷新令牌换取新的令牌对
	RefreshToken(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*auth.TokenPair, error)
	// StoreRefreshToken 持久化刷新令牌
	StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error
	// RevokeToken 吊销指定令牌
	RevokeToken(ctx context.Context, tokenHash string, expiresAt time.Time) error
	// IsTokenRevoked 检查令牌是否已被吊销
	IsTokenRevoked(ctx context.Context, tokenHash string) bool
}
