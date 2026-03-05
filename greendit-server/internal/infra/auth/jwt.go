// Package auth 提供JWT认证相关功能
// 负责JWT token的生成、验证和解析，用于用户身份认证
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors" // 错误处理包
	"fmt"
	"time" // 时间处理包

	"github.com/golang-jwt/jwt/v5" // JWT库，用于token生成和验证
)

// 预定义错误类型，用于JWT验证过程中的错误处理
var (
	// ErrInvalidToken 无效令牌时返回的错误
	ErrInvalidToken = errors.New("invalid token") // 无效token错误
	// ErrExpiredToken 过期令牌时返回的错误
	ErrExpiredToken = errors.New("token has expired") // token已过期错误
)

// Claims JWT声明结构体
// 包含User信息和标准JWT声明字段
type Claims struct {
	UserID               uint   `json:"user_id"`              // 用户ID，用于标识token所属用户
	Username             string `json:"username"`             // 用户名，便于在不查询数据库的情况下获取用户信息
	TokenType            string `json:"token_type,omitempty"` // Token类型：access 或 refresh
	jwt.RegisteredClaims        // 嵌入标准JWT声明（如过期时间、签发时间等）
}

// TokenPair 双Token结构体
// 包含Access Token和Refresh Token
type TokenPair struct {
	AccessToken  string `json:"access_token"`  // 访问令牌，用于API访问
	RefreshToken string `json:"refresh_token"` // 刷新令牌，用于获取新的访问令牌
}

// GenerateTokenPair 生成双Token对
// 根据User信息创建Access Token和Refresh Token
// 参数：
//
//	userID: 用户ID
//	username: 用户名
//	secret: JWT签名密钥
//	accessExpireHours: Access Token过期时间（小时）
//	refreshExpireDays: Refresh Token过期时间（天）
//
// 返回：
//
//	*TokenPair: 包含Access Token和Refresh Token的结构体
//	error: 生成过程中的错误
func GenerateTokenPair(userID uint, username string, secret []byte, accessExpireHours, refreshExpireDays int) (*TokenPair, error) {
	// 生成Access Token
	accessClaims := &Claims{
		UserID:    userID,
		Username:  username,
		TokenType: "access",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(accessExpireHours) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenStr, err := accessToken.SignedString(secret)
	if err != nil {
		return nil, err
	}

	// 生成Refresh Token
	jti, err := generateTokenID()
	if err != nil {
		return nil, err
	}
	refreshClaims := &Claims{
		UserID:    userID,
		Username:  username,
		TokenType: "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        jti,
			ExpiresAt: jwt.NewNumericDate(time.Now().AddDate(0, 0, refreshExpireDays)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenStr, err := refreshToken.SignedString(secret)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessTokenStr,
		RefreshToken: refreshTokenStr,
	}, nil
}

// generateTokenID 生成随机 refresh token 的 JTI 标识
func generateTokenID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// HashToken 对token进行哈希（用于安全存储或黑名单）
func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// ValidateToken 验证JWT token
// 解析并验证JWT token的有效性，包括签名验证和过期时间检查
// 参数：
//
//	tokenString: 要验证的JWT token字符串
//	secret: JWT签名密钥
//
// 返回：
//
//	*Claims: 解析后的用户声明信息
//	error: 验证过程中的错误
func ValidateToken(tokenString string, secret []byte) (*Claims, error) {
	// 创建Claims实例用于接收解析结果
	claims := &Claims{}

	// 解析token并验证签名
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// 防止算法混淆攻击（alg: none / RS256 替换等）
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return secret, nil
	})

	if err != nil {
		// 解析过程中出现错误（如格式错误、签名验证失败等）
		return nil, err
	}

	if !token.Valid {
		// tokenInvalid（通常不会到达这里，因为ParseWithClaims会返回错误）
		return nil, ErrInvalidToken
	}

	// 检查token是否已过期
	// ParseWithClaims会自动检查，这里显式检查提供更清晰的错误信息
	if claims.ExpiresAt.Time.Before(time.Now()) {
		return nil, ErrExpiredToken
	}

	// 验证成功，返回User声明信息
	return claims, nil
}

// ValidateRefreshToken 验证Refresh Token
// 专门验证Refresh Token的有效性，并确保它是Refresh类型的token
// 参数：
//
//	tokenString: 要验证的Refresh Token字符串
//	secret: JWT签名密钥
//
// 返回：
//
//	*Claims: 解析后的用户声明信息
//	error: 验证过程中的错误
func ValidateRefreshToken(tokenString string, secret []byte) (*Claims, error) {
	// 验证token
	claims, err := ValidateToken(tokenString, secret)
	if err != nil {
		return nil, err
	}

	// 检查token类型是否为refresh
	if claims.TokenType != "refresh" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}
