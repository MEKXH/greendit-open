package ports

import (
	"context"
	"time"

	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/infra/auth"
)

// AuthRepository 定义认证相关的数据访问接口（由适配器实现）
type AuthRepository interface {
	CheckUserExists(ctx context.Context, username, email string) (exists bool, isUsername bool, err error)
	Login(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error)
	GetProfile(ctx context.Context, userID uint) (*domainuser.Profile, error)
	ValidateUser(ctx context.Context, username, password string) (*domainuser.Profile, error)
	RefreshToken(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*auth.TokenPair, error)
	StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error
	RevokeToken(ctx context.Context, tokenHash string, expiresAt time.Time) error
	IsTokenRevoked(ctx context.Context, tokenHash string) bool
}
