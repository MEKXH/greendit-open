// Package api 提供API路由设置功能
// 本文件定义User相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterUserRoutes 注册用户相关的路由，包括用户信息查询、资料更新、帖子收藏和用户关注等功能
func RegisterUserRoutes(rg *gin.RouterGroup, userHandler *handlers.UserHandler, authRequired, optionalAuth, writeRateLimiter gin.HandlerFunc) {
	users := rg.Group("/users")
	{
		users.GET("/:username", userHandler.GetUser)
		users.GET("/:username/posts", userHandler.GetUserPosts)
		users.GET("/:username/comments", userHandler.GetUserComments)
		users.GET("/:username/saved", optionalAuth, userHandler.GetSavedPosts)
		users.PUT("/profile", authRequired, writeRateLimiter, userHandler.UpdateProfile)
		users.PUT("/privacy", authRequired, writeRateLimiter, userHandler.UpdatePrivacySettings)
		users.GET("/:username/owned-comm", authRequired, userHandler.GetUserOwnedCommunities)
		users.GET("/:username/subscriptions", authRequired, userHandler.GetUserSubscriptions)

		// Post收藏相关
		users.POST("/posts/:id/save", authRequired, writeRateLimiter, userHandler.SavePost)
		users.DELETE("/posts/:id/unsave", authRequired, writeRateLimiter, userHandler.UnsavePost)
		users.GET("/posts/:id/saved", authRequired, userHandler.CheckPostSaved)

		// User关注相关
		users.POST("/:username/follow", authRequired, writeRateLimiter, userHandler.FollowUser)
		users.POST("/:username/unfollow", authRequired, writeRateLimiter, userHandler.UnfollowUser)
		users.GET("/:username/follow", authRequired, userHandler.CheckFollowStatus)
		users.GET("/:username/followers", userHandler.GetFollowers)
		users.GET("/:username/following", userHandler.GetFollowing)
		users.GET("/:username/follow-stats", userHandler.GetFollowStats)
	}
}
