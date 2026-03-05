package middleware

import (
	domainupload "greendit-server/internal/domain/upload"

	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// 定义文件上传的默认限制常量
const (
	// MaxFileSize 单文件上传大小上限
	MaxFileSize = 10 << 20 // 10MB - 单个文件最大大小（10 * 1024 * 1024 字节）
	// MaxMemory  multipart 表单解析的内存上限
	MaxMemory = 32 << 20 // 32MB - 用于解析multipart表单的内存限制
)

// FileUploadConfig 文件上传配置结构体
// 用于定义不同类型文件上传的验证Rules
type FileUploadConfig struct {
	MaxFileSize  int64    // 最大文件大小限制（字节）
	AllowedTypes []string // 允许的文件扩展名（如 [".jpg", ".png"]，空切片表示不限制类型）
	TypeName     string   // 类型名称，用于错误提示（如 "图片"、"文档"）
}

// ImageUpload 专用于图片上传的中间件
// 只允许图片类型，最大10MB
func ImageUpload() gin.HandlerFunc {
	return FileUpload(FileUploadConfig{
		MaxFileSize:  10 << 20, // 10MB
		AllowedTypes: []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp"},
		TypeName:     "图片",
	})
}

// GeneralFileUpload 通用文件上传中间件
// 支持所有配置的文件类型，根据类型设置大小限制
func GeneralFileUpload() gin.HandlerFunc {
	return FileUpload(FileUploadConfig{
		MaxFileSize:  500 << 20,  // 500MB（最大限制，具体限制在验证时确定）
		AllowedTypes: []string{}, // 空切片表示支持所有配置的类型
		TypeName:     "文件",
	})
}

// validateFileContent 验证文件内容（Magic Bytes）
func validateFileContent(file multipart.File, expectedTypes []string) (bool, string) {
	// 读取前512字节用于类型检测
	buffer := make([]byte, 512)
	n, err := file.Read(buffer)
	if err != nil && err != io.EOF {
		return false, ""
	}

	// 重置文件指针
	if _, err := file.Seek(0, 0); err != nil {
		return false, ""
	}

	// 检测Content-Type
	contentType := domainupload.NormalizeContentType(http.DetectContentType(buffer[:n]))

	// 如果没有指定期望类型，只返回检测到的类型
	if len(expectedTypes) == 0 {
		return true, contentType
	}

	// 检查是否匹配期望类型
	for _, expected := range expectedTypes {
		// 精确匹配
		if contentType == domainupload.NormalizeContentType(expected) {
			return true, contentType
		}
		// 通配符匹配 (e.g. image/ matches image/jpeg)
		if strings.HasSuffix(domainupload.NormalizeContentType(expected), "/*") {
			prefix := strings.TrimSuffix(domainupload.NormalizeContentType(expected), "/*")
			if strings.HasPrefix(contentType, prefix) {
				return true, contentType
			}
		}
	}

	return false, contentType
}

// FileUpload 文件上传中间件核心实现
// 根据配置进行文件类型和大小验证
// 主要功能：
//  1. 检查内容-Type头是否存在
//  2. 解析multipart表单数据
//  3. 验证文件类型（如果指定了允许类型）
//  4. 验证文件大小限制
//  5. 验证文件内容（Magic Bytes）
//
// 参数：config - 文件上传配置
// 返回：Gin中间件函数
func FileUpload(config FileUploadConfig) gin.HandlerFunc {
	// 如果传入的文件大小限制Invalid，使用默认值
	if config.MaxFileSize <= 0 {
		config.MaxFileSize = MaxFileSize
	}

	return func(c *gin.Context) {
		// 1. 检查内容-Type头
		contentType := c.GetHeader("Content-Type")
		if contentType == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Content-Type header is required"})
			c.Abort()
			return
		}

		// 2. 设置请求体大小限制
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, config.MaxFileSize+1024)

		// 3. 预先检查内容-Length头
		contentLengthStr := c.GetHeader("Content-Length")
		if contentLengthStr != "" {
			contentLength, err := strconv.ParseInt(contentLengthStr, 10, 64)
			if err == nil && contentLength > config.MaxFileSize {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{
					"error":    config.TypeName + "文件过大",
					"max_size": config.MaxFileSize,
				})
				c.Abort()
				return
			}
		}

		// 4. 解析multipart表单
		if err := c.Request.ParseMultipartForm(MaxMemory); err != nil {
			if err.Error() == "http: request body too large" {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{
					"error":    "请求体过大",
					"max_size": config.MaxFileSize,
				})
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"error": "解析表单失败: " + err.Error()})
			}
			c.Abort()
			return
		}

		// 5. 验证上传的文件
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件失败: " + err.Error()})
			c.Abort()
			return
		}
		defer file.Close()

		// 6. 验证文件扩展名
		var ext string
		if len(config.AllowedTypes) > 0 {
			ext = strings.ToLower(filepath.Ext(header.Filename))
			allowed := false
			for _, allowedExt := range config.AllowedTypes {
				if ext == strings.ToLower(allowedExt) {
					allowed = true
					break
				}
			}
			if !allowed {
				c.JSON(http.StatusUnsupportedMediaType, gin.H{
					"error": "不支持的" + config.TypeName + "类型，只支持: " + strings.Join(config.AllowedTypes, ", "),
				})
				c.Abort()
				return
			}
		}

		// 7. 验证文件内容 (Magic Bytes)
		// 如果指定了AllowedTypes，我们需要根据扩展名找到对应的MIME类型
		var expectedMimeTypes []string
		if len(config.AllowedTypes) > 0 {
			// 如果是ImageUpload，我们知道只允许图片
			if config.TypeName == "图片" {
				expectedMimeTypes = []string{"image/*"} // 通配符匹配所有图片
			} else {
				// 尝试查找对应的MIME类型
				fileInfo, ok := domainupload.GetFileTypeInfoByExt(ext)
				if ok {
					expectedMimeTypes = fileInfo.MimeTypes
				}
			}
		}

		// 执行Content验证
		if isValid, detectedType := validateFileContent(file, expectedMimeTypes); !isValid {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{
				"error":         "文件内容与扩展名不匹配",
				"detected_type": detectedType,
				"expected_type": config.TypeName,
			})
			c.Abort()
			return
		}

		// 8. 验证文件大小
		if header.Size > config.MaxFileSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":       config.TypeName + "文件大小超出限制",
				"max_size":    config.MaxFileSize,
				"max_size_mb": float64(config.MaxFileSize) / (1 << 20),
			})
			c.Abort()
			return
		}

		c.Set("upload_file", file)
		c.Set("upload_header", header)
		c.Next()
	}
}

// globalMaxFileSize 是 SmartFileUpload 中请求体的全局硬限制。
// 声明为变量以便测试中覆盖。
// 默认值：502MB（500MB 最大文件 + 2MB 缓冲）
var globalMaxFileSize int64 = 502 << 20

// SmartFileUpload 智能文件上传中间件
// 根据文件扩展名自动确定大小限制，无需手动配置
func SmartFileUpload() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 检查内容-Type头
		contentType := c.GetHeader("Content-Type")
		if contentType == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Content-Type header is required"})
			c.Abort()
			return
		}

		// 设置全局硬限制以防止 DoS 攻击
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, globalMaxFileSize)

		// 2. 解析multipart表单
		if err := c.Request.ParseMultipartForm(MaxMemory); err != nil {
			if err.Error() == "http: request body too large" {
				c.JSON(http.StatusRequestEntityTooLarge, gin.H{
					"error":       "请求体过大",
					"max_size":    globalMaxFileSize,
					"max_size_mb": float64(globalMaxFileSize) / (1 << 20),
				})
				c.Abort()
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"error": "解析表单失败: " + err.Error()})
			c.Abort()
			return
		}

		// 3. 获取上传的文件
		file, header, err := c.Request.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "获取文件失败: " + err.Error()})
			c.Abort()
			return
		}
		defer file.Close()

		// 4. 根据文件扩展名验证类型和大小
		ext := strings.ToLower(filepath.Ext(header.Filename))
		fileInfo, supported := domainupload.GetFileTypeInfoByExt(ext)
		if !supported {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{"error": "不支持的文件类型: " + ext})
			c.Abort()
			return
		}

		// 5. 验证文件内容 (Magic Bytes)
		if isValid, detectedType := validateFileContent(file, fileInfo.MimeTypes); !isValid {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{
				"error":         "文件内容与扩展名不匹配",
				"detected_type": detectedType,
				"file_type":     fileInfo.Category,
			})
			c.Abort()
			return
		}

		// 6. 验证文件大小
		if header.Size > fileInfo.MaxSize {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error":       "文件大小超出限制",
				"max_size":    fileInfo.MaxSize,
				"max_size_mb": float64(fileInfo.MaxSize) / (1 << 20),
				"file_type":   fileInfo.Category,
			})
			c.Abort()
			return
		}

		// 7. 将验证过的文件信息保存到上下文中
		c.Set("upload_file", file)
		c.Set("upload_header", header)
		c.Set("file_category", fileInfo.Category)
		c.Next()
	}
}
