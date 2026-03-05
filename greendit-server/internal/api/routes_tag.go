// Package api 提供API路由设置功能
// 本文件定义Tag相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterTagRoutes 注册标签相关的路由，包括热门标签查询、标签搜索以及标签的 CRUD 操作
func RegisterTagRoutes(rg *gin.RouterGroup, tagHandler *handlers.TagHandler, authRequired, writeRateLimiter gin.HandlerFunc) {
	tags := rg.Group("/tags")
	{
		tags.GET("/popular", tagHandler.GetPopularTags)
		tags.GET("/search", tagHandler.SearchTags)
		tags.GET("/:id", tagHandler.GetTagByID)
		tags.POST("", authRequired, writeRateLimiter, tagHandler.CreateTag)
		tags.PUT("/:id", authRequired, writeRateLimiter, tagHandler.UpdateTag)
		tags.DELETE("/:id", authRequired, writeRateLimiter, tagHandler.DeleteTag)
	}
}
