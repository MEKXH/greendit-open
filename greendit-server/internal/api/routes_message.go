// Package api 提供API路由设置功能
// 本文件定义Message相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"

	"github.com/gin-gonic/gin"
)

// RegisterMessageRoutes 注册私信相关的路由，包括 WebSocket 实时通信、会话管理、消息的 CRUD、批量操作及消息撤回
func RegisterMessageRoutes(rg *gin.RouterGroup, messageHandler *handlers.MessageHandler, authRequired, writeRateLimiter gin.HandlerFunc) {
	messages := rg.Group("/messages")
	{
		// WebSocket
		messages.GET("/connect", messageHandler.ConnectWebSocket)
		messages.POST("/send", authRequired, writeRateLimiter, messageHandler.SendRealtimeMessage)
		messages.GET("/online", authRequired, messageHandler.GetOnlineUsers)
		messages.GET("/status/:user_id", authRequired, messageHandler.CheckUserOnlineStatus)

		// Conversation
		messages.GET("/conversations", authRequired, messageHandler.GetConversations)
		messages.PUT("/conversation/:user_id/read", authRequired, writeRateLimiter, messageHandler.MarkConversationAsRead)
		messages.DELETE("/conversation/:user_id", authRequired, writeRateLimiter, messageHandler.DeleteConversation)

		// HTTP
		messages.POST("", authRequired, writeRateLimiter, messageHandler.SendMessage)
		messages.GET("/:id", authRequired, messageHandler.GetMessage)
		messages.GET("/conversation/:user_id", authRequired, messageHandler.GetConversation)
		messages.PUT("/:id/read", authRequired, writeRateLimiter, messageHandler.MarkAsRead)
		messages.DELETE("/:id", authRequired, writeRateLimiter, messageHandler.DeleteMessage)
		messages.GET("/unread/count", authRequired, messageHandler.GetUnreadCount)
		messages.POST("/bulk/read", authRequired, writeRateLimiter, messageHandler.BulkMarkAsRead)
		messages.POST("/bulk/delete", authRequired, writeRateLimiter, messageHandler.BulkDelete)
		messages.GET("/search", authRequired, messageHandler.SearchMessages)

		// 撤回
		messages.POST("/:id/revoke", authRequired, writeRateLimiter, messageHandler.RevokeMessage)
		messages.POST("/batch/revoke", authRequired, writeRateLimiter, messageHandler.BatchRevokeMessages)
		messages.GET("/revoked", authRequired, messageHandler.GetRevokedMessages)
	}
}
