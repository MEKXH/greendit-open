// Package api 提供API路由设置功能
// 本文件定义Community相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"
	appuser "greendit-server/internal/app/user"
	"greendit-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterCommunityRoutes 注册社区相关的路由，包括社区的 CRUD、订阅管理以及管理员社区列表查询
func RegisterCommunityRoutes(rg *gin.RouterGroup, communityHandler *handlers.CommunityHandler, userService appuser.Service, authRequired, optionalAuth, writeRateLimiter gin.HandlerFunc) {
	communities := rg.Group("/communities")
	{
		communities.GET("", optionalAuth, communityHandler.GetCommunities)
		communities.POST("", authRequired, writeRateLimiter, communityHandler.CreateCommunity)
		communities.GET("/:name", optionalAuth, communityHandler.GetCommunity)
		communities.PUT("/:name", authRequired, writeRateLimiter, communityHandler.UpdateCommunity)
		communities.DELETE("/:name", authRequired, writeRateLimiter, communityHandler.DeleteCommunity)
		communities.GET("/:name/posts", optionalAuth, communityHandler.GetCommunityPosts)

		// Community订阅管理
		communities.POST("/:name/subscribe", authRequired, writeRateLimiter, communityHandler.SubscribeCommunity)
		communities.DELETE("/:name/unsubscribe", authRequired, writeRateLimiter, communityHandler.UnsubscribeCommunity)
		communities.GET("/:name/subscription", authRequired, communityHandler.CheckSubscriptionStatus)
		communities.GET("/:name/subscribers", communityHandler.GetCommunitySubscribers)
		communities.PUT("/:name/subscription/settings", authRequired, writeRateLimiter, communityHandler.UpdateSubscriptionSettings)
		communities.GET("/:name/subscription/stats", communityHandler.GetSubscriptionStats)
	}

	admin := rg.Group("/admin")
	{
		admin.GET("/communities", authRequired, middleware.AdminRequired(userService), writeRateLimiter, communityHandler.GetAllCommunities)
	}
}
