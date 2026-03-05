// Package middleware 提供HTTP中间件功能
// 文件上传测试 - 验证上传中间件的文件类型和大小验证功能
package middleware

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// TestFileUpload_MagicBytes 测试文件上传的 Magic Bytes 验证功能
// 验证中间件能够通过文件Content（而不是扩展名）正确识别文件类型
func TestFileUpload_MagicBytes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		filename       string
		content        []byte
		contentType    string
		expectedStatus int
		expectedError  string
	}{
		{
			name:           "Valid JPEG",
			filename:       "test.jpg",
			content:        []byte{0xFF, 0xD8, 0xFF, 0xE0}, // JPEG magic bytes
			contentType:    "image/jpeg",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Fake JPEG (Text file)",
			filename:       "fake.jpg",
			content:        []byte("This is a text file disguised as JPEG"),
			contentType:    "image/jpeg",
			expectedStatus: http.StatusUnsupportedMediaType,
			expectedError:  "文件内容与扩展名不匹配",
		},
		{
			name:           "Valid Text",
			filename:       "test.txt",
			content:        []byte("This is a text file"),
			contentType:    "text/plain",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Fake Text (JPEG file)",
			filename:       "fake.txt",
			content:        []byte{0xFF, 0xD8, 0xFF, 0xE0}, // JPEG magic bytes
			contentType:    "text/plain",
			expectedStatus: http.StatusUnsupportedMediaType, // Should fail because we expect text but got binary/jpeg
			expectedError:  "文件内容与扩展名不匹配",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 设置带 SmartFileUpload 中间件的路由
			r := gin.New()
			r.POST("/upload", SmartFileUpload(), func(c *gin.Context) {
				c.String(http.StatusOK, "OK")
			})

			// 创建 multipart 表单请求体缓冲区
			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)

			// 创建表单文件
			part, err := writer.CreateFormFile("file", tt.filename)
			assert.NoError(t, err)
			part.Write(tt.content)
			writer.Close()

			// 创建请求
			req := httptest.NewRequest("POST", "/upload", body)
			req.Header.Set("Content-Type", writer.FormDataContentType())

			// 记录响应
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			// Assertions
			if w.Code != tt.expectedStatus {
				t.Logf("Expected status %d, got %d. Body: %s", tt.expectedStatus, w.Code, w.Body.String())
			}
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				assert.Contains(t, w.Body.String(), tt.expectedError)
			}
		})
	}
}

// TestImageUpload_MagicBytes 测试图片上传的 Magic Bytes 验证功能
// 验证 ImageUpload 中间件能够正确识别常见图片格式
func TestImageUpload_MagicBytes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		filename       string
		content        []byte
		expectedStatus int
	}{
		{
			name:           "Valid PNG",
			filename:       "test.png",
			content:        []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, // Complete PNG magic bytes
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Invalid Content (Text)",
			filename:       "test.png",
			content:        []byte("This is not a PNG"),
			expectedStatus: http.StatusUnsupportedMediaType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.POST("/upload", ImageUpload(), func(c *gin.Context) {
				c.String(http.StatusOK, "OK")
			})

			body := &bytes.Buffer{}
			writer := multipart.NewWriter(body)
			part, err := writer.CreateFormFile("file", tt.filename)
			assert.NoError(t, err)
			part.Write(tt.content)
			writer.Close()

			req := httptest.NewRequest("POST", "/upload", body)
			req.Header.Set("Content-Type", writer.FormDataContentType())

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tt.expectedStatus {
				t.Logf("Expected status %d, got %d. Body: %s", tt.expectedStatus, w.Code, w.Body.String())
			}
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// TestSmartFileUpload_GlobalSizeLimit 测试智能文件上传的全局大小限制
// 验证超过全局限制的请求会被正确拒绝
func TestSmartFileUpload_GlobalSizeLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 覆盖全局限制用于测试
	originalLimit := globalMaxFileSize
	globalMaxFileSize = 100 // 100 bytes
	defer func() { globalMaxFileSize = originalLimit }()

	r := gin.New()
	r.POST("/upload", SmartFileUpload(), func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	// 创建超过 100 字节的请求体
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	part, err := writer.CreateFormFile("file", "test.txt")
	assert.NoError(t, err)
	// 写入足够多的数据以超过 100 字节（含 header）
	part.Write(bytes.Repeat([]byte("a"), 200))
	writer.Close()

	req := httptest.NewRequest("POST", "/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	assert.Contains(t, w.Body.String(), "请求体过大")
}
