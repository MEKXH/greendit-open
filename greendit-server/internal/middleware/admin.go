// Package middleware 提供HTTP中间件功能
// 管理员权限验证 - 检查用户是否为系统管理员
package middleware

import (
	"net/http"

	appuser "greendit-server/internal/app/user"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin"
)

// AdminRequired 管理员权限验证中间件
// 该中间件要求请求必须包含有效的JWT token，并且用户必须是管理员
// 适用于仅限管理员访问的API端点
// 参数：userService - 用户服务实例
//
// 返回：Gin中间件函数
func AdminRequired(userService appuser.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		if userService == nil {
			dto.SendServiceErrorResponse(c, errx.NewInternalError("User service unavailable"), "User service unavailable")
			c.Abort()
			return
		}
		svc := userService
		// 首先执行认证检查
		userID, exists := c.Get("user_id")
		if !exists {
			// 如果没有UserID，返回401错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authentication required"})
			c.Abort()
			return
		}

		// 获取User信息
		isAdmin, err := svc.IsSystemAdmin(c.Request.Context(), userID.(uint))
		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "User not found"})
			c.Abort()
			return
		}

		// 检查User是否为管理员
		if !isAdmin {
			c.JSON(http.StatusForbidden, gin.H{"error": "Administrator privileges required"})
			c.Abort()
			return
		}

		// User是管理员，继续处理请求
		c.Next()
	}
}
