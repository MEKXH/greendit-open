package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"greendit-server/internal/api/handlers"
	appupload "greendit-server/internal/app/upload"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type multipartFileStub struct {
	*bytes.Reader
}

func (m *multipartFileStub) Close() error { return nil }

type uploadServiceStub struct {
	appupload.Service

	uploadImageFn func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error)
	uploadFileFn  func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error)
	deleteFileFn  func(ctx context.Context, userID uint, url string) error
}

func (s uploadServiceStub) UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
	if s.uploadImageFn != nil {
		return s.uploadImageFn(ctx, userID, file, fileName, size)
	}
	return "", nil
}

func (s uploadServiceStub) UploadFile(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error) {
	if s.uploadFileFn != nil {
		return s.uploadFileFn(ctx, userID, file, fileName, size, category)
	}
	return "", nil
}

func (s uploadServiceStub) DeleteFile(ctx context.Context, userID uint, url string) error {
	if s.deleteFileFn != nil {
		return s.deleteFileFn(ctx, userID, url)
	}
	return nil
}

func (s uploadServiceStub) GetSupportedTypes(ctx context.Context) map[string][]string {
	return map[string][]string{
		"image": {".jpg", ".png"},
	}
}

func makeUploadFile(filename string, content string) (multipart.File, *multipart.FileHeader) {
	data := []byte(content)
	return &multipartFileStub{Reader: bytes.NewReader(data)}, &multipart.FileHeader{
		Filename: filename,
		Size:     int64(len(data)),
	}
}

func TestUploadHandler_UploadImage(t *testing.T) {
	t.Run("成功上传图片", func(t *testing.T) {
		file, header := makeUploadFile("avatar.png", "abc")
		handler := handlers.NewUploadHandler(uploadServiceStub{
			uploadImageFn: func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, "avatar.png", fileName)
				assert.Equal(t, int64(3), size)
				return "https://cdn.example.com/avatar.png", nil
			},
		})

		router := setupTestRouter()
		router.POST("/upload/image", func(c *gin.Context) {
			c.Set("user_id", uint(1))
			c.Set("upload_file", file)
			c.Set("upload_header", header)
			handler.UploadImage(c)
		})

		req, _ := http.NewRequest("POST", "/upload/image", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "https://cdn.example.com/avatar.png", data["url"])
		assert.Equal(t, "avatar.png", data["filename"])
		assert.Equal(t, "image", data["file_type"])
	})

	t.Run("未认证返回401", func(t *testing.T) {
		file, header := makeUploadFile("avatar.png", "abc")
		handler := handlers.NewUploadHandler(uploadServiceStub{})

		router := setupTestRouter()
		router.POST("/upload/image", func(c *gin.Context) {
			c.Set("upload_file", file)
			c.Set("upload_header", header)
			handler.UploadImage(c)
		})

		req, _ := http.NewRequest("POST", "/upload/image", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("缺少文件上下文返回400", func(t *testing.T) {
		handler := handlers.NewUploadHandler(uploadServiceStub{})
		router := setupTestRouter()
		router.POST("/upload/image", func(c *gin.Context) {
			c.Set("user_id", uint(1))
			handler.UploadImage(c)
		})

		req, _ := http.NewRequest("POST", "/upload/image", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("缺少文件头上下文返回400", func(t *testing.T) {
		file, _ := makeUploadFile("avatar.png", "abc")
		handler := handlers.NewUploadHandler(uploadServiceStub{})
		router := setupTestRouter()
		router.POST("/upload/image", func(c *gin.Context) {
			c.Set("user_id", uint(1))
			c.Set("upload_file", file)
			handler.UploadImage(c)
		})

		req, _ := http.NewRequest("POST", "/upload/image", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestUploadHandler_DeleteImage(t *testing.T) {
	t.Run("成功删除图片", func(t *testing.T) {
		handler := handlers.NewUploadHandler(uploadServiceStub{
			deleteFileFn: func(ctx context.Context, userID uint, url string) error {
				assert.Equal(t, uint(2), userID)
				assert.Equal(t, "https://cdn.example.com/a.png", url)
				return nil
			},
		})

		router := setupTestRouter()
		router.DELETE("/upload/delete", func(c *gin.Context) {
			c.Set("user_id", uint(2))
			handler.DeleteImage(c)
		})

		req, _ := http.NewRequest("DELETE", "/upload/delete", strings.NewReader(`{"url":"https://cdn.example.com/a.png"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("请求体缺少url返回400", func(t *testing.T) {
		handler := handlers.NewUploadHandler(uploadServiceStub{})
		router := setupTestRouter()
		router.DELETE("/upload/delete", func(c *gin.Context) {
			c.Set("user_id", uint(2))
			handler.DeleteImage(c)
		})

		req, _ := http.NewRequest("DELETE", "/upload/delete", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("未认证返回401", func(t *testing.T) {
		handler := handlers.NewUploadHandler(uploadServiceStub{})
		router := setupTestRouter()
		router.DELETE("/upload/delete", handler.DeleteImage)

		req, _ := http.NewRequest("DELETE", "/upload/delete", strings.NewReader(`{"url":"https://cdn.example.com/a.png"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestUploadHandler_UploadFile(t *testing.T) {
	t.Run("成功上传通用文件", func(t *testing.T) {
		file, header := makeUploadFile("doc.pdf", "xyz")
		handler := handlers.NewUploadHandler(uploadServiceStub{
			uploadFileFn: func(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error) {
				assert.Equal(t, uint(3), userID)
				assert.Equal(t, "doc.pdf", fileName)
				assert.Equal(t, int64(3), size)
				assert.Equal(t, "document", category)
				return "https://cdn.example.com/doc.pdf", nil
			},
		})

		router := setupTestRouter()
		router.POST("/upload/file", func(c *gin.Context) {
			c.Set("user_id", uint(3))
			c.Set("upload_file", file)
			c.Set("upload_header", header)
			c.Set("file_category", "document")
			handler.UploadFile(c)
		})

		req, _ := http.NewRequest("POST", "/upload/file", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		json.Unmarshal(w.Body.Bytes(), &response)
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "document", data["file_type"])
		assert.Equal(t, "https://cdn.example.com/doc.pdf", data["url"])
	})

	t.Run("缺少文件类别返回400", func(t *testing.T) {
		file, header := makeUploadFile("doc.pdf", "xyz")
		handler := handlers.NewUploadHandler(uploadServiceStub{})

		router := setupTestRouter()
		router.POST("/upload/file", func(c *gin.Context) {
			c.Set("user_id", uint(3))
			c.Set("upload_file", file)
			c.Set("upload_header", header)
			handler.UploadFile(c)
		})

		req, _ := http.NewRequest("POST", "/upload/file", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestUploadHandler_GetSupportedTypes(t *testing.T) {
	handler := handlers.NewUploadHandler(nil)
	router := setupTestRouter()
	router.GET("/upload/supported-types", handler.GetSupportedTypes)

	req, _ := http.NewRequest("GET", "/upload/supported-types", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	data := response["data"].(map[string]interface{})
	supported := data["supported_types"].(map[string]interface{})
	assert.NotEmpty(t, supported)
	_, hasImage := supported["image"]
	assert.Equal(t, true, hasImage)
}

func TestUploadHandler_RequireServiceUnavailable(t *testing.T) {
	handler := handlers.NewUploadHandler(nil)
	router := setupTestRouter()
	router.POST("/upload/image", func(c *gin.Context) {
		c.Set("user_id", uint(1))
		handler.UploadImage(c)
	})

	req, _ := http.NewRequest("POST", "/upload/image", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "上传服务不可用", response["message"])
}
