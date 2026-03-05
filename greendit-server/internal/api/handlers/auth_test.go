// Package handlers 认证处理器单元测试
// 使用表驱动测试模式，遵循 Go 社区最佳实践
package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"greendit-server/internal/api/handlers"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"
	"greendit-server/internal/infra/auth"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type authServiceAdapter struct {
	*mocks.MockAuthService
}

func (a authServiceAdapter) Register(ctx context.Context, input domainuser.RegisterInput) (*domainuser.Profile, error) {
	return a.MockAuthService.Register(ctx, input)
}

func (a authServiceAdapter) Login(ctx context.Context, input domainuser.LoginInput) (*domainuser.Profile, error) {
	return a.MockAuthService.Login(ctx, input)
}

func (a authServiceAdapter) GetProfile(ctx context.Context, userID uint) (*domainuser.Profile, error) {
	return a.MockAuthService.GetProfile(ctx, userID)
}

func (a authServiceAdapter) ValidateUser(ctx context.Context, username, password string) (*domainuser.Profile, error) {
	return a.MockAuthService.ValidateUser(ctx, username, password)
}

func (a authServiceAdapter) RefreshToken(ctx context.Context, refreshToken string, accessExpireHours, refreshExpireDays int, secret []byte) (*auth.TokenPair, error) {
	return a.MockAuthService.RefreshToken(ctx, refreshToken, accessExpireHours, refreshExpireDays, secret)
}

func (a authServiceAdapter) StoreRefreshToken(ctx context.Context, userID uint, refreshToken string, expiresAt time.Time) error {
	return a.MockAuthService.StoreRefreshToken(ctx, userID, refreshToken, expiresAt)
}

func (a authServiceAdapter) RevokeToken(ctx context.Context, tokenHash string, expiresAt time.Time) error {
	return a.MockAuthService.RevokeToken(ctx, tokenHash, expiresAt)
}

func (a authServiceAdapter) IsTokenRevoked(ctx context.Context, tokenHash string) bool {
	return false
}

func init() {
	gin.SetMode(gin.TestMode)
}

// setupTestRouter 创建测试用的 Gin 路由器
func setupTestRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	return router
}

// createTestConfig 创建测试配置
func createTestConfig() *config.Config {
	return &config.Config{
		JWT: config.JWTConfig{
			Secret:                 "test-secret-key-at-least-32-chars-long",
			AccessTokenExpireHours: 1,
			RefreshTokenExpireDays: 7,
		},
	}
}

// =============================================================================
// Register Handler Tests - 表驱动测试
// =============================================================================

func TestAuthHandler_Register(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		setupMocks     func(*mocks.MockAuthService)
		expectedStatus int
		expectedCode   float64
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功注册用户",
			requestBody: `{"username":"testuser","email":"test@example.com","password":"Password123!"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				expectedUser := &domainuser.Profile{
					Username: "testuser",
					Email:    "test@example.com",
				}
				expectedUser.ID = 1

				// 使用 struct 验证参数
				as.EXPECT().Register(mock.Anything, mock.MatchedBy(func(input domainuser.RegisterInput) bool {
					return input.Username == "testuser" && input.Email == "test@example.com"
				})).Return(expectedUser, nil)
				as.EXPECT().StoreRefreshToken(mock.Anything, uint(1), mock.Anything, mock.Anything).Return(nil)
			},
			expectedStatus: http.StatusCreated,
			expectedCode:   float64(http.StatusCreated),
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data, ok := resp["data"].(map[string]interface{})
				assert.True(t, ok, "response should have data field")
				assert.NotEmpty(t, data["access_token"], "should return access token")
				assert.NotEmpty(t, data["refresh_token"], "should return refresh token")
			},
		},
		{
			name:           "用户名为空时返回验证错误",
			requestBody:    `{"username":"","email":"test@example.com","password":"Password123!"}`,
			setupMocks:     func(as *mocks.MockAuthService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "密码复杂度不足时返回错误(无大写)",
			requestBody: `{"username":"testuser","email":"test@example.com","password":"password123!"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().Register(mock.Anything, mock.MatchedBy(func(input domainuser.RegisterInput) bool {
					return input.Username == "testuser"
				})).Return(nil, errx.NewValidationError("密码必须包含至少一个大写字母"))
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "密码复杂度不足时返回错误(无特殊字符)",
			requestBody: `{"username":"testuser","email":"test@example.com","password":"Password123"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().Register(mock.Anything, mock.MatchedBy(func(input domainuser.RegisterInput) bool {
					return input.Username == "testuser"
				})).Return(nil, errx.NewValidationError("密码必须包含至少一个特殊字符"))
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "邮箱格式错误时返回验证错误",
			requestBody:    `{"username":"testuser","email":"invalid-email","password":"Password123!"}`,
			setupMocks:     func(as *mocks.MockAuthService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "密码过短时返回验证错误",
			requestBody:    `{"username":"testuser","email":"test@example.com","password":"123"}`,
			setupMocks:     func(as *mocks.MockAuthService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "用户名已存在时返回冲突错误",
			requestBody: `{"username":"existinguser","email":"new@example.com","password":"Password123!"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().Register(mock.Anything, mock.MatchedBy(func(input domainuser.RegisterInput) bool {
					return input.Username == "existinguser"
				})).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeDuplicate,
					Message: "用户名已存在",
				})
			},
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockAuthService := mocks.NewMockAuthService(t)
			cfg := createTestConfig()

			tt.setupMocks(mockAuthService)

			authHandler := handlers.NewAuthHandler(authServiceAdapter{mockAuthService}, cfg)
			router := setupTestRouter()
			router.POST("/auth/register", authHandler.Register)

			// Act
			req, _ := http.NewRequest("POST", "/auth/register", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code, "HTTP status code mismatch")

			if tt.checkResponse != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				tt.checkResponse(t, response)
			}
		})
	}
}

// =============================================================================
// Login Handler Tests - 表驱动测试
// =============================================================================

func TestAuthHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		setupMocks     func(*mocks.MockAuthService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功登录",
			requestBody: `{"username":"testuser","password":"Password123!"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				expectedUser := &domainuser.Profile{
					Username: "testuser",
					Email:    "test@example.com",
				}
				expectedUser.ID = 1

				// 使用 struct 验证登录参数
				as.EXPECT().Login(mock.Anything, mock.MatchedBy(func(input domainuser.LoginInput) bool {
					return input.Username == "testuser"
				})).Return(expectedUser, nil)
				as.EXPECT().StoreRefreshToken(mock.Anything, uint(1), mock.Anything, mock.Anything).Return(nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				assert.Equal(t, "success", resp["message"])
				data := resp["data"].(map[string]interface{})
				assert.NotEmpty(t, data["access_token"])
				assert.NotEmpty(t, data["refresh_token"])
				user := data["user"].(map[string]interface{})
				assert.Equal(t, "testuser", user["username"])
			},
		},
		{
			name:        "用户名或密码错误",
			requestBody: `{"username":"testuser","password":"wrongpassword"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().Login(mock.Anything, mock.MatchedBy(func(input domainuser.LoginInput) bool {
					return input.Username == "testuser"
				})).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeUnauthorized,
					Message: "用户名或密码错误",
				})
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "用户不存在",
			requestBody: `{"username":"nonexistent","password":"Password123!"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().Login(mock.Anything, mock.MatchedBy(func(input domainuser.LoginInput) bool {
					return input.Username == "nonexistent"
				})).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeUnauthorized,
					Message: "用户名或密码错误",
				})
			},
			expectedStatus: http.StatusUnauthorized, // 安全考虑：不暴露用户是否存在
		},
		{
			name:           "请求体为空",
			requestBody:    `{}`,
			setupMocks:     func(as *mocks.MockAuthService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockAuthService := mocks.NewMockAuthService(t)
			cfg := createTestConfig()

			tt.setupMocks(mockAuthService)

			authHandler := handlers.NewAuthHandler(authServiceAdapter{mockAuthService}, cfg)
			router := setupTestRouter()
			router.POST("/auth/login", authHandler.Login)

			// Act
			req, _ := http.NewRequest("POST", "/auth/login", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				tt.checkResponse(t, response)
			}
		})
	}
}

// =============================================================================
// GetProfile Handler Tests - 表驱动测试
// =============================================================================

func TestAuthHandler_GetProfile(t *testing.T) {
	tests := []struct {
		name           string
		userID         *uint // nil 表示未认证
		setupMocks     func(*mocks.MockAuthService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:   "成功获取用户资料",
			userID: func() *uint { id := uint(1); return &id }(),
			setupMocks: func(as *mocks.MockAuthService) {
				expectedUser := &domainuser.Profile{
					Username: "testuser",
					Email:    "test@example.com",
					Bio:      "Test bio",
				}
				expectedUser.ID = 1

				// 精确验证 userID
				as.EXPECT().GetProfile(mock.Anything, uint(1)).Return(expectedUser, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, "testuser", data["username"])
				assert.Equal(t, "test@example.com", data["email"])
			},
		},
		{
			name:           "未认证时返回401",
			userID:         nil,
			setupMocks:     func(as *mocks.MockAuthService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:   "用户不存在时返回404",
			userID: func() *uint { id := uint(999); return &id }(),
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().GetProfile(mock.Anything, uint(999)).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "用户不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockAuthService := mocks.NewMockAuthService(t)
			cfg := createTestConfig()

			tt.setupMocks(mockAuthService)

			authHandler := handlers.NewAuthHandler(authServiceAdapter{mockAuthService}, cfg)
			router := setupTestRouter()

			// 根据是否有 userID 设置不同的处理器
			if tt.userID != nil {
				router.GET("/auth/profile", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					authHandler.GetProfile(c)
				})
			} else {
				router.GET("/auth/profile", authHandler.GetProfile)
			}

			// Act
			req, _ := http.NewRequest("GET", "/auth/profile", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				tt.checkResponse(t, response)
			}
		})
	}
}

// =============================================================================
// Logout Handler Tests - 表驱动测试
// =============================================================================

func TestAuthHandler_Logout(t *testing.T) {
	tests := []struct {
		name           string
		setupMocks     func(*mocks.MockAuthService)
		token          string
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name: "成功登出",
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().RevokeToken(mock.Anything, mock.Anything, mock.Anything).Return(nil)
			},
			token: func() string {
				pair, _ := auth.GenerateTokenPair(1, "testuser", []byte("test-secret-key-at-least-32-chars-long"), 1, 7)
				return pair.AccessToken
			}(),
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				assert.Equal(t, "success", resp["message"])
			},
		},
		{
			name:           "未提供有效的认证信息",
			setupMocks:     func(as *mocks.MockAuthService) {},
			token:          "",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "无效的令牌",
			setupMocks:     func(as *mocks.MockAuthService) {},
			token:          "invalid-token",
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "服务不可用",
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().RevokeToken(mock.Anything, mock.Anything, mock.Anything).Return(errx.NewInternalError("服务内部错误"))
			},
			token: func() string {
				pair, _ := auth.GenerateTokenPair(1, "testuser", []byte("test-secret-key-at-least-32-chars-long"), 1, 7)
				return pair.AccessToken
			}(),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockAuthService := mocks.NewMockAuthService(t)
			cfg := createTestConfig()

			tt.setupMocks(mockAuthService)

			authHandler := handlers.NewAuthHandler(authServiceAdapter{mockAuthService}, cfg)
			router := setupTestRouter()
			router.POST("/auth/logout", authHandler.Logout)

			req, _ := http.NewRequest("POST", "/auth/logout", nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				tt.checkResponse(t, response)
			}
		})
	}
}

// =============================================================================
// RefreshToken Handler Tests - 表驱动测试
// =============================================================================

func TestAuthHandler_RefreshToken(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		setupMocks     func(*mocks.MockAuthService)
		useNilService  bool
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功刷新令牌",
			requestBody: `{"refresh_token":"valid-refresh-token"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().RefreshToken(
					mock.Anything,
					"valid-refresh-token",
					1,
					7,
					[]byte("test-secret-key-at-least-32-chars-long"),
				).Return(&auth.TokenPair{
					AccessToken:  "new-access-token",
					RefreshToken: "new-refresh-token",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, "new-access-token", data["access_token"])
				assert.Equal(t, "new-refresh-token", data["refresh_token"])
			},
		},
		{
			name:           "请求参数错误返回400",
			requestBody:    `{}`,
			setupMocks:     func(as *mocks.MockAuthService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:        "刷新令牌无效返回401",
			requestBody: `{"refresh_token":"expired-token"}`,
			setupMocks: func(as *mocks.MockAuthService) {
				as.EXPECT().RefreshToken(
					mock.Anything,
					"expired-token",
					1,
					7,
					[]byte("test-secret-key-at-least-32-chars-long"),
				).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeUnauthorized,
					Message: "刷新令牌无效",
				})
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "服务不可用返回500",
			requestBody:    `{"refresh_token":"valid-refresh-token"}`,
			setupMocks:     func(as *mocks.MockAuthService) {},
			useNilService:  true,
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := createTestConfig()
			router := setupTestRouter()

			var authHandler *handlers.AuthHandler
			if tt.useNilService {
				authHandler = handlers.NewAuthHandler(nil, cfg)
			} else {
				mockAuthService := mocks.NewMockAuthService(t)
				tt.setupMocks(mockAuthService)
				authHandler = handlers.NewAuthHandler(authServiceAdapter{mockAuthService}, cfg)
			}

			router.POST("/auth/refresh", authHandler.RefreshToken)

			req, _ := http.NewRequest("POST", "/auth/refresh", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				var response map[string]interface{}
				err := json.Unmarshal(w.Body.Bytes(), &response)
				assert.NoError(t, err)
				tt.checkResponse(t, response)
			}
		})
	}
}
