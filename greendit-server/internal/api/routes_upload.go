// Package api 提供API路由设置功能
// 本文件定义上传相关的路由配置
package api

import (
	"greendit-server/internal/api/handlers"
	"greendit-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterUploadRoutes 注册文件上传相关的路由，包括图片上传、文件上传、文件删除及支持的文件类型查询
func RegisterUploadRoutes(rg *gin.RouterGroup, uploadHandler *handlers.UploadHandler, authRequired gin.HandlerFunc, uploadRateLimiter gin.HandlerFunc) {
	upload := rg.Group("/upload")
	{
		upload.POST("/image", authRequired, uploadRateLimiter, middleware.ImageUpload(), uploadHandler.UploadImage)
		upload.POST("/file", authRequired, uploadRateLimiter, middleware.SmartFileUpload(), uploadHandler.UploadFile)
		upload.DELETE("/delete", authRequired, uploadHandler.DeleteImage)
		upload.GET("/supported-types", uploadHandler.GetSupportedTypes)
	}
}
