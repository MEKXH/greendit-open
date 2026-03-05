// Package middleware 包含HTTP中间件功能
// CORS中间件负责处理跨域资源共享(Cross-Origin Resource Sharing)策略
package middleware

import (
	"greendit-server/internal/infra/config" // 引入配置包

	"github.com/gin-contrib/cors" // Gin的CORS中间件扩展
	"github.com/gin-gonic/gin"    // Gin HTTP web框架
)

// CORS 跨域资源共享中间件
// 该中间件配置并启用CORS支持，允许前端应用从不同域名访问API
// CORS是浏览器安全策略，防止恶意网站访问其他域的资源
// 通过正确配置CORS，我们可以安全地允许指定的前端应用访问我们的API
// 参数：cfg - 应用程序配置，包含CORS允许的域名列表
// 返回：配置好的Gin中间件函数
func CORS(cfg *config.Config) gin.HandlerFunc {
	// 创建CORS配置
	corsConfig := cors.Config{
		AllowOrigins:     cfg.CORS.AllowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}

	// 返回CORS中间件
	return cors.New(corsConfig)
}
