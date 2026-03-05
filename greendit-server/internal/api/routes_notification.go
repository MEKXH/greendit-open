// Package api 提供API路由设置功能
// 本文件定义Notification相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"
	appuser "greendit-server/internal/app/user"
	"greendit-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterNotificationRoutes 注册通知相关的路由，包括通知的查询与删除、已读标记、批量操作、广播通知、通知设置及统计
func RegisterNotificationRoutes(rg *gin.RouterGroup, notificationHandler *handlers.NotificationHandler, userService appuser.Service, authRequired gin.HandlerFunc, limitPerMinute int, enabled bool) {
	notifications := rg.Group("/notifications")
	notifications.Use(middleware.NotificationRateLimit(limitPerMinute, enabled))
	{
		notifications.GET("", authRequired, notificationHandler.GetNotifications)
		notifications.GET("/:id", authRequired, notificationHandler.GetNotification)
		notifications.PUT("/:id/read", authRequired, notificationHandler.MarkAsRead)
		notifications.POST("/read-all", authRequired, notificationHandler.MarkAllAsRead)
		notifications.DELETE("/:id", authRequired, notificationHandler.DeleteNotification)
		notifications.GET("/unread/count", authRequired, notificationHandler.GetUnreadCount)
		notifications.POST("/bulk/read", authRequired, notificationHandler.BulkMarkAsRead)
		notifications.POST("/bulk/delete", authRequired, notificationHandler.BulkDelete)
		notifications.POST("/broadcast", authRequired, middleware.AdminRequired(userService), notificationHandler.BroadcastNotification)
		notifications.GET("/settings", authRequired, notificationHandler.GetNotificationSettings)
		notifications.PUT("/settings", authRequired, notificationHandler.UpdateNotificationSettings)
		notifications.GET("/stats", authRequired, notificationHandler.GetNotificationStats)
	}
}
