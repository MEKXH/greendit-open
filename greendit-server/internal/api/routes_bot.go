// Package api 提供API路由设置功能
// 本文件定义机器人相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"
	appuser "greendit-server/internal/app/user"
	"greendit-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterBotRoutes 注册 Bot 相关路由
func RegisterBotRoutes(rg *gin.RouterGroup, botHandler *handlers.BotHandler, userService appuser.Service, authRequired, writeRateLimiter gin.HandlerFunc) {
	bots := rg.Group("/bots")
	{
		bots.GET("", botHandler.ListBots)
		bots.GET("/stats", authRequired, middleware.AdminRequired(userService), writeRateLimiter, botHandler.GetBotStats)
	}
}
