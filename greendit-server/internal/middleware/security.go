package middleware

import (
	"fmt"
	"strings"

	"greendit-server/internal/infra/config"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders 安全头中间件
// 该中间件添加各种HTTP安全头，以提高应用程序的安全性
// 它可以防止各种常见的Web攻击，如XSS、点击劫持、MIME嗅探等
func SecurityHeaders(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 防止MIME类型混淆攻击
		// 告诉浏览器必须遵守Content-Type头中声明的MIME类型，不要尝试猜测
		c.Header("X-Content-Type-Options", "nosniff")

		// 防止点击劫持攻击
		// 禁止页面被嵌入到iframe中（除非是同源）
		// 如果需要允许特定域名嵌入，可以使用 内容-Security-Policy: frame-ancestors
		c.Header("X-Frame-Options", "SAMEORIGIN")

		// 启用浏览器的XSS过滤器（对于旧版浏览器）
		// 如果检测到跨站脚本攻击，浏览器将阻止页面加载
		c.Header("X-XSS-Protection", "1; mode=block")

		// 控制Referer头的发送策略
		// 当从HTTPS跳转到HTTP时，不发送Referer
		// 在同源请求时发送完整的URL，跨域请求时只发送源（协议、域名、端口）
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

		// Content-Security-Policy (CSP)
		// 这是一个复杂的头部，需要根据具体应用仔细配置
		// 启用基本的 CSP 配置，防止 XSS 攻击
		// default-src 'self': 默认只加载同源资源
		// script-src 'self': 允许同源脚本
		// style-src 'self' 'unsafe-inline': 允许同源样式和内联样式 (Vue/Shadcn 需要)
		// img-src 'self' data: https: blob: : 允许图片来自同源、HTTPS 和 data URI/blobs
		// font-src 'self' data: : 允许字体来自同源和 data URI
		// object-src 'none': 禁止 <object>, <embed>, <applet> 元素，防止Flash/Java等插件攻击
		// base-uri 'self': 限制 <base> 标签的 URI 只能是同源，防止 base 标签劫持
		connectSrc := buildConnectSrc(c, cfg)
		c.Header("Content-Security-Policy", fmt.Sprintf("default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https: blob:; font-src 'self' data:; connect-src %s; object-src 'none'; base-uri 'self';", connectSrc))

		// Permissions-Policy
		// 控制浏览器功能的访问权限，禁用敏感且不必要的功能
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=(), payment=(), usb=(), vr=(), interest-cohort=()")

		// HTTP严格传输安全 (HSTS)
		// 强制浏览器在指定时间内（这里是1年）只使用HTTPS连接访问该网站
		// 注意：只有在启用HTTPS时才应设置此头，且应小心配置以免锁定User
		// if c.Request.TLS != nil {
		// 	c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		// }

		c.Next()
	}
}

// buildConnectSrc 构建 CSP 的 connect-src 指令
// 默认只允许同源与本服务 WebSocket 连接，避免开放过宽的目标范围
func buildConnectSrc(c *gin.Context, cfg *config.Config) string {
	_ = cfg // 保留扩展点（如后续按配置放行额外域名）

	host := c.Request.Host
	if forwardedHost := c.GetHeader("X-Forwarded-Host"); forwardedHost != "" {
		// 仅取第一个值，避免逗号分隔的多值导致注入风险
		host = strings.Split(forwardedHost, ",")[0]
	}
	host = strings.TrimSpace(strings.TrimRight(host, "/"))
	if host == "" {
		return "'self'"
	}

	// 允许同源请求 + 明确允许本服务的 ws/wss
	return fmt.Sprintf("'self' ws://%s wss://%s", host, host)
}
