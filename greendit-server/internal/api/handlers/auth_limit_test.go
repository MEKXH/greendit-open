// Package handlers 认证限流相关的单元测试
package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"greendit-server/internal/dto"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
)

// TestAuthDTOLimits 验证认证 DTO 是否正确执行长度限制。
// 直接测试 Gin 绑定验证逻辑。
func TestAuthDTOLimits(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 初始化验证器引擎（与 Gin 一致）
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 如有自定义验证规则可在此注册，标准 'max' 标签开箱即用
		_ = v
	}

	t.Run("LoginRequest Limits", func(t *testing.T) {
		router := gin.New()
		router.POST("/login", func(c *gin.Context) {
			var req dto.LoginRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.Status(http.StatusOK)
		})

		// Test Case 1: Valid Login Request
		t.Run("Valid Request", func(t *testing.T) {
			req := dto.LoginRequest{
				Username: "validuser",
				Password: "validpassword",
			}
			jsonBytes, _ := json.Marshal(req)
			w := httptest.NewRecorder()
			reqHttp, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonBytes)))
			router.ServeHTTP(w, reqHttp)
			assert.Equal(t, http.StatusOK, w.Code)
		})

		// Test Case 2: User名称 too long (>255)
		t.Run("Username Too Long", func(t *testing.T) {
			req := dto.LoginRequest{
				Username: strings.Repeat("a", 256),
				Password: "validpassword",
			}
			jsonBytes, _ := json.Marshal(req)
			w := httptest.NewRecorder()
			reqHttp, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonBytes)))
			router.ServeHTTP(w, reqHttp)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), "Username")
		})

		// Test Case 3: Password too long (>100)
		t.Run("Password Too Long", func(t *testing.T) {
			req := dto.LoginRequest{
				Username: "validuser",
				Password: strings.Repeat("a", 101),
			}
			jsonBytes, _ := json.Marshal(req)
			w := httptest.NewRecorder()
			reqHttp, _ := http.NewRequest("POST", "/login", strings.NewReader(string(jsonBytes)))
			router.ServeHTTP(w, reqHttp)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), "Password")
		})
	})

	t.Run("RegisterRequest Limits", func(t *testing.T) {
		router := gin.New()
		router.POST("/register", func(c *gin.Context) {
			var req dto.RegisterRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
			c.Status(http.StatusOK)
		})

		// Test Case 1: Valid Register Request
		t.Run("Valid Request", func(t *testing.T) {
			req := dto.RegisterRequest{
				Username: "validuser",
				Email:    "valid@example.com",
				Password: "validpassword",
			}
			jsonBytes, _ := json.Marshal(req)
			w := httptest.NewRecorder()
			reqHttp, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonBytes)))
			router.ServeHTTP(w, reqHttp)
			assert.Equal(t, http.StatusOK, w.Code)
		})

		// Test Case 2: Email too long (>255)
		t.Run("Email Too Long", func(t *testing.T) {
			// 构造格式合法但超长的邮箱
			longEmail := "a" + strings.Repeat("b", 245) + "@example.com"
			if len(longEmail) <= 255 {
				longEmail = "a" + strings.Repeat("b", 250) + "@example.com"
			}

			req := dto.RegisterRequest{
				Username: "validuser",
				Email:    longEmail,
				Password: "validpassword",
			}
			jsonBytes, _ := json.Marshal(req)
			w := httptest.NewRecorder()
			reqHttp, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonBytes)))
			router.ServeHTTP(w, reqHttp)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), "Email")
		})

		// Test Case 3: Password too long (>100)
		t.Run("Password Too Long", func(t *testing.T) {
			req := dto.RegisterRequest{
				Username: "validuser",
				Email:    "valid@example.com",
				Password: strings.Repeat("a", 101),
			}
			jsonBytes, _ := json.Marshal(req)
			w := httptest.NewRecorder()
			reqHttp, _ := http.NewRequest("POST", "/register", strings.NewReader(string(jsonBytes)))
			router.ServeHTTP(w, reqHttp)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), "Password")
		})
	})
}
