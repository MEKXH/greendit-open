// Package testutils 提供测试辅助工具
// 用于简化单元测试的编写
package testutils

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
)

// SetupTestRouter 创建测试用的 Gin 路由器
// 禁用 Gin 的日志输出以保持测试输出干净
func SetupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(gin.Recovery())
	return router
}

// MakeRequest 发起测试 HTTP 请求
// 返回 HTTP 响应记录器，用于后续验证
func MakeRequest(router *gin.Engine, method, path string, body interface{}) *httptest.ResponseRecorder {
	var reqBody *bytes.Reader
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewReader(jsonBytes)
	} else {
		reqBody = bytes.NewReader([]byte{})
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	return w
}

// MakeRequestWithAuth 发起带认证的测试 HTTP 请求
func MakeRequestWithAuth(router *gin.Engine, method, path, token string, body interface{}) *httptest.ResponseRecorder {
	var reqBody *bytes.Reader
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewReader(jsonBytes)
	} else {
		reqBody = bytes.NewReader([]byte{})
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	router.ServeHTTP(w, req)
	return w
}

// ParseResponse 解析 JSON 响应到指定结构体
func ParseResponse(w *httptest.ResponseRecorder, v interface{}) error {
	return json.Unmarshal(w.Body.Bytes(), v)
}

// APIResponse 通用 API 响应结构（用于测试）
type APIResponse struct {
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
	Error   interface{}            `json:"error,omitempty"`
}

// AssertStatusCode 断言状态码
func AssertStatusCode(expected, actual int) bool {
	return expected == actual
}

// SetupGinContext 创建测试用的 Gin 上下文
// 参数 userID 可选，用于模拟已认证用户
func SetupGinContext(userID *uint) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	if userID != nil {
		c.Set("user_id", *userID)
	}

	return c, w
}

// SetupGinContextWithRequest 创建带请求的 Gin 上下文
func SetupGinContextWithRequest(method, path string, body interface{}, userID *uint) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	var reqBody *bytes.Reader
	if body != nil {
		jsonBytes, _ := json.Marshal(body)
		reqBody = bytes.NewReader(jsonBytes)
	} else {
		reqBody = bytes.NewReader([]byte{})
	}

	req, _ := http.NewRequest(method, path, reqBody)
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	if userID != nil {
		c.Set("user_id", *userID)
	}

	return c, w
}

// Ptr 返回任意类型值的指针（泛型辅助函数）
func Ptr[T any](v T) *T {
	return &v
}
