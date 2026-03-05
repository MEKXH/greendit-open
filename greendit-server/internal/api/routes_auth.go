// Package api 提供API路由设置功能
// 本文件定义认证相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"
	"greendit-server/internal/infra/config"

	"github.com/gin-gonic/gin"
)

// RegisterAuthRoutes 注册认证相关的路由，包括用户注册、登录、令牌刷新和个人信息获取
func RegisterAuthRoutes(rg *gin.RouterGroup, authHandler *handlers.AuthHandler, authRequired gin.HandlerFunc, authRateLimiter gin.HandlerFunc, cfg *config.Config) {
	auth := rg.Group("/auth")
	{
		auth.POST("/register", authRateLimiter, authHandler.Register)
		auth.POST("/login", authRateLimiter, authHandler.Login)
		auth.POST("/logout", authRequired, authHandler.Logout)
		auth.POST("/refresh", authRateLimiter, authHandler.RefreshToken)
		auth.GET("/profile", authRequired, authHandler.GetProfile)
	}
}
