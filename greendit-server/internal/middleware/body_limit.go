package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// BodySizeLimit 限制请求体大小中间件
// 使用 http.MaxBytesReader 防止过大的请求体导致内存溢出或DoS攻击
// limit: 最大字节数
func BodySizeLimit(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查 Content-Length（如果存在），提供快速反馈
		if c.Request.ContentLength > limit {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "request body too large",
			})
			return
		}

		// 使用 MaxBytesReader 包装 Body
		// 当读取超过限制时，Read 会返回错误，并且连接会关闭
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}
