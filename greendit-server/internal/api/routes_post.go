// Package api 提供API路由设置功能
// 本文件定义Post相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterPostRoutes 注册帖子和评论相关的路由，包括帖子的 CRUD、标签查询、投票以及评论的 CRUD 和投票
func RegisterPostRoutes(rg *gin.RouterGroup, postHandler *handlers.PostHandler, commentHandler *handlers.CommentHandler, tagHandler *handlers.TagHandler, voteHandler *handlers.VoteHandler, authRequired, optionalAuth, writeRateLimiter gin.HandlerFunc) {
	posts := rg.Group("/posts")
	{
		posts.GET("", optionalAuth, postHandler.GetPosts)
		posts.POST("", authRequired, writeRateLimiter, postHandler.CreatePost)
		posts.GET("/:id", optionalAuth, postHandler.GetPost)
		posts.PUT("/:id", authRequired, writeRateLimiter, postHandler.UpdatePost)
		posts.DELETE("/:id", authRequired, writeRateLimiter, postHandler.DeletePost)

		// Tag相关
		posts.GET("/:id/tags", tagHandler.GetTagsByPostID)

		// 投票功能
		posts.POST("/:id/vote", authRequired, writeRateLimiter, voteHandler.VotePost)

		// 评论相关
		posts.GET("/:id/comments", optionalAuth, commentHandler.GetComments)
		posts.POST("/:id/comments", authRequired, writeRateLimiter, commentHandler.CreateComment)
	}

	comments := rg.Group("/comments")
	{
		comments.PUT("/:id", authRequired, writeRateLimiter, commentHandler.UpdateComment)
		comments.DELETE("/:id", authRequired, writeRateLimiter, commentHandler.DeleteComment)
		comments.POST("/:id/vote", authRequired, writeRateLimiter, voteHandler.VoteComment)
	}
}
