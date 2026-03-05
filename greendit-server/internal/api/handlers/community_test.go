// Package handlers 社区处理器单元测试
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
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/dto"
	"greendit-server/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type communityServiceAdapter struct {
	*mocks.MockCommunityService
}

func (c communityServiceAdapter) CreateCommunity(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
	return c.MockCommunityService.CreateCommunity(input)
}

func (c communityServiceAdapter) GetCommunityByName(ctx context.Context, name string) (*domaincommunity.Community, error) {
	return c.MockCommunityService.GetCommunityByName(name)
}

func (c communityServiceAdapter) GetCommunityByID(ctx context.Context, id uint) (*domaincommunity.Community, error) {
	return c.MockCommunityService.GetCommunityByID(id)
}

func (c communityServiceAdapter) GetCommunities(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error) {
	return c.MockCommunityService.GetCommunities(page, limit, userID)
}

func (c communityServiceAdapter) GetCommunitiesWithQuery(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error) {
	return c.MockCommunityService.GetCommunitiesWithQuery(page, limit, orderBy, orderDirection, search, userID)
}

func (c communityServiceAdapter) GetAllCommunities(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error) {
	return c.MockCommunityService.GetAllCommunities(page, limit)
}

func (c communityServiceAdapter) UpdateCommunity(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error {
	return c.MockCommunityService.UpdateCommunity(communityID, userID, updates)
}

func (c communityServiceAdapter) DeleteCommunity(ctx context.Context, communityID uint, userID uint) error {
	return c.MockCommunityService.DeleteCommunity(communityID, userID)
}

func (c communityServiceAdapter) GetCommunityPosts(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return c.MockCommunityService.GetCommunityPosts(communityID, sortBy, page, limit)
}

func (c communityServiceAdapter) GetCommunityPostsWithQuery(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return c.MockCommunityService.GetCommunityPostsWithQuery(communityID, sortBy, orderBy, orderDirection, search, page, limit)
}

func (c communityServiceAdapter) SubscribeCommunity(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
	return c.MockCommunityService.SubscribeCommunity(userID, communityName, notificationEnabled)
}

func (c communityServiceAdapter) UnsubscribeCommunity(ctx context.Context, userID uint, communityName string) error {
	return c.MockCommunityService.UnsubscribeCommunity(userID, communityName)
}

func (c communityServiceAdapter) IsSubscribed(ctx context.Context, userID uint, communityName string) (bool, error) {
	return c.MockCommunityService.IsSubscribed(userID, communityName)
}

func (c communityServiceAdapter) GetSubscribers(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error) {
	return c.MockCommunityService.GetSubscribers(communityName, page, limit)
}

func (c communityServiceAdapter) GetSubscribersWithQuery(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error) {
	return c.MockCommunityService.GetSubscribersWithQuery(communityName, page, limit, orderBy, orderDirection, search)
}

func (c communityServiceAdapter) GetUserSubscriptions(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error) {
	return c.MockCommunityService.GetUserSubscriptions(userID, page, limit)
}

func (c communityServiceAdapter) UpdateSubscriptionSettings(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error {
	return c.MockCommunityService.UpdateSubscriptionSettings(userID, communityName, notificationEnabled, muteUntil)
}

func (c communityServiceAdapter) GetSubscriptionStats(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error) {
	return c.MockCommunityService.GetSubscriptionStats(communityName)
}

func (c communityServiceAdapter) UpdateSubscriptionCounts(ctx context.Context, communityID uint) error {
	return c.MockCommunityService.UpdateSubscriptionCounts(communityID)
}

// =============================================================================
// GetCommunities Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_GetCommunities(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:        "成功获取社区列表",
			queryParams: "?page=1&page_size=10",
			setupMocks: func(cs *mocks.MockCommunityService) {
				communities := []domaincommunity.Community{
					{ID: 1, Name: "golang", Title: "Go Programming"},
					{ID: 2, Name: "webdev", Title: "Web Development"},
				}
				cs.EXPECT().GetCommunitiesWithQuery(
					mock.Anything, // page
					mock.Anything, // limit
					mock.Anything, // orderBy
					mock.Anything, // orderDirection
					mock.Anything, // search
					mock.Anything, // userID
				).Return(communities, int64(2), nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "空社区列表",
			queryParams: "",
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunitiesWithQuery(
					mock.Anything, mock.Anything, mock.Anything,
					mock.Anything, mock.Anything, mock.Anything,
				).Return([]domaincommunity.Community{}, int64(0), nil)
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)

			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()
			router.GET("/communities", communityHandler.GetCommunities)

			req, _ := http.NewRequest("GET", "/communities"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// GetCommunity Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_GetCommunity(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:          "成功获取社区详情",
			communityName: "golang",
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{
					ID:          1,
					Name:        "golang",
					Title:       "Go Programming",
					Description: "Community for Go developers",
				}
				// 精确验证Community名
				cs.EXPECT().GetCommunityByName("golang").Return(community, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, "golang", data["name"])
				assert.Equal(t, "Go Programming", data["title"])
			},
		},
		{
			name:          "社区不存在返回404",
			communityName: "nonexistent",
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("nonexistent").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "社区不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)

			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()
			router.GET("/communities/:name", communityHandler.GetCommunity)

			req, _ := http.NewRequest("GET", "/communities/"+tt.communityName, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.checkResponse != nil {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				tt.checkResponse(t, response)
			}
		})
	}
}

// =============================================================================
// CreateCommunity Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_CreateCommunity(t *testing.T) {
	tests := []struct {
		name           string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:        "成功创建社区",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"name":"newcommunity","description":"A new community description"}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				// 验证创建Community参数
				cs.EXPECT().CreateCommunity(mock.MatchedBy(func(c domaincommunity.CreateInput) bool {
					return c.Name == "newcommunity" && c.OwnerID == uint(1)
				})).Return(uint(1), nil)
				cs.EXPECT().GetCommunityByID(uint(1)).Return(&domaincommunity.Community{ID: 1, Name: "newcommunity"}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "未认证返回401",
			userID:         nil,
			requestBody:    `{"name":"newcommunity","description":"A new community"}`,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "社区名已存在返回409",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"name":"golang","description":"Go Programming description"}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().CreateCommunity(mock.Anything).Return(uint(0), &dto.ServiceError{
					Code:    dto.ErrCodeDuplicate,
					Message: "社区名称已存在",
				})
			},
			expectedStatus: http.StatusConflict,
		},
		{
			name:           "缺少描述返回400",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{"name":"newcommunity"}`,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)

			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/communities", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					communityHandler.CreateCommunity(c)
				})
			} else {
				router.POST("/communities", communityHandler.CreateCommunity)
			}

			req, _ := http.NewRequest("POST", "/communities", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// SubscribeCommunity Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_SubscribeCommunity(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		userID         *uint
		body           string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:          "成功订阅社区",
			communityName: "golang",
			userID:        func() *uint { id := uint(1); return &id }(),
			body:          `{"notification_enabled": true}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				// 精确验证参数
				cs.EXPECT().SubscribeCommunity(uint(1), "golang", true).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			communityName:  "golang",
			userID:         nil,
			body:           `{"notification_enabled": true}`,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:          "社区不存在返回404",
			communityName: "nonexistent",
			userID:        func() *uint { id := uint(1); return &id }(),
			body:          `{"notification_enabled": true}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().SubscribeCommunity(uint(1), "nonexistent", true).Return(&dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "社区不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)

			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/communities/:name/subscribe", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					communityHandler.SubscribeCommunity(c)
				})
			} else {
				router.POST("/communities/:name/subscribe", communityHandler.SubscribeCommunity)
			}

			req, _ := http.NewRequest("POST", "/communities/"+tt.communityName+"/subscribe", strings.NewReader(tt.body))
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// UnsubscribeCommunity Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_UnsubscribeCommunity(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		userID         *uint
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:          "成功取消订阅",
			communityName: "golang",
			userID:        func() *uint { id := uint(1); return &id }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().UnsubscribeCommunity(uint(1), "golang").Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			communityName:  "golang",
			userID:         nil,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)

			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.DELETE("/communities/:name/unsubscribe", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					communityHandler.UnsubscribeCommunity(c)
				})
			} else {
				router.DELETE("/communities/:name/unsubscribe", communityHandler.UnsubscribeCommunity)
			}

			req, _ := http.NewRequest("DELETE", "/communities/"+tt.communityName+"/unsubscribe", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// CheckSubscriptionStatus Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_CheckSubscriptionStatus(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		userID         *uint
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
		isSubscribed   bool
	}{
		{
			name:          "已订阅社区",
			communityName: "golang",
			userID:        func() *uint { id := uint(1); return &id }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().IsSubscribed(uint(1), "golang").Return(true, nil)
			},
			expectedStatus: http.StatusOK,
			isSubscribed:   true,
		},
		{
			name:          "未订阅社区",
			communityName: "golang",
			userID:        func() *uint { id := uint(1); return &id }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().IsSubscribed(uint(1), "golang").Return(false, nil)
			},
			expectedStatus: http.StatusOK,
			isSubscribed:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)

			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			router.GET("/communities/:name/subscription", func(c *gin.Context) {
				c.Set("user_id", *tt.userID)
				communityHandler.CheckSubscriptionStatus(c)
			})

			req, _ := http.NewRequest("GET", "/communities/"+tt.communityName+"/subscription", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			data := response["data"].(map[string]interface{})
			assert.Equal(t, tt.isSubscribed, data["is_subscribed"])
		})
	}
}

// =============================================================================
// GetAllCommunities Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_GetAllCommunities(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功获取全量社区列表",
			queryParams: "?page=1&page_size=2",
			setupMocks: func(cs *mocks.MockCommunityService) {
				communities := []domaincommunity.Community{
					{
						ID:          1,
						Name:        "golang",
						Title:       "Go Programming",
						Description: "Go developers hub",
						Owner: &domaincommunity.UserSummary{
							ID:         100,
							Username:   "admin",
							Avatar:     "avatar.png",
							Karma:      999,
							IsVerified: true,
						},
					},
					{
						ID:          2,
						Name:        "rust",
						Title:       "Rustaceans",
						Description: "Rust language",
					},
				}
				cs.EXPECT().GetAllCommunities(1, 2).Return(communities, int64(2), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 2)
				first := data[0].(map[string]interface{})
				assert.Equal(t, "golang", first["name"])
				user := first["user"].(map[string]interface{})
				assert.Equal(t, "admin", user["username"])

				pagination := resp["pagination"].(map[string]interface{})
				assert.Equal(t, float64(2), pagination["total"])
			},
		},
		{
			name:        "空列表也返回成功",
			queryParams: "",
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetAllCommunities(1, 10).Return([]domaincommunity.Community{}, int64(0), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 0)
			},
		},
		{
			name:           "查询参数非法返回400",
			queryParams:    "?page=bad",
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()
			router.GET("/admin/communities", communityHandler.GetAllCommunities)

			req, _ := http.NewRequest("GET", "/admin/communities"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.checkResponse != nil {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				tt.checkResponse(t, response)
			}
		})
	}
}

func TestCommunityHandler_GetAllCommunities_ServiceUnavailable(t *testing.T) {
	communityHandler := handlers.NewCommunityHandler(nil, nil, nil)
	router := setupTestRouter()
	router.GET("/admin/communities", communityHandler.GetAllCommunities)

	req, _ := http.NewRequest("GET", "/admin/communities", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)

	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "Community service unavailable", response["message"])
}

// =============================================================================
// UpdateCommunity Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_UpdateCommunity(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:          "成功更新社区",
			communityName: "golang",
			userID:        func() *uint { id := uint(7); return &id }(),
			requestBody:   `{"title":"Go社区","description":"更新后的描述"}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("golang").Return(&domaincommunity.Community{
					ID:   1,
					Name: "golang",
				}, nil)
				cs.EXPECT().UpdateCommunity(uint(1), uint(7), mock.MatchedBy(func(updates map[string]interface{}) bool {
					return updates["title"] == "Go社区" &&
						updates["description"] == "更新后的描述" &&
						len(updates) == 2
				})).Return(nil)
				cs.EXPECT().GetCommunityByID(uint(1)).Return(&domaincommunity.Community{
					ID:          1,
					Name:        "golang",
					Title:       "Go社区",
					Description: "更新后的描述",
					OwnerID:     7,
				}, nil)
				cs.EXPECT().IsSubscribed(uint(7), "golang").Return(true, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, "golang", data["name"])
				assert.Equal(t, "Go社区", data["title"])
				assert.Equal(t, true, data["is_subscribed"])
			},
		},
		{
			name:           "未认证返回401",
			communityName:  "golang",
			userID:         nil,
			requestBody:    `{"title":"Go社区"}`,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:          "请求体格式错误返回400",
			communityName: "golang",
			userID:        func() *uint { id := uint(7); return &id }(),
			requestBody:   `{"title":`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("golang").Return(&domaincommunity.Community{
					ID:   1,
					Name: "golang",
				}, nil)
			},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:          "社区不存在返回404",
			communityName: "missing",
			userID:        func() *uint { id := uint(7); return &id }(),
			requestBody:   `{"title":"Go社区"}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("missing").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "社区不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:          "无权限更新返回403",
			communityName: "golang",
			userID:        func() *uint { id := uint(7); return &id }(),
			requestBody:   `{"title":"Go社区"}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("golang").Return(&domaincommunity.Community{
					ID:   1,
					Name: "golang",
				}, nil)
				cs.EXPECT().UpdateCommunity(uint(1), uint(7), mock.Anything).Return(&dto.ServiceError{
					Code:    dto.ErrCodeForbidden,
					Message: "无权限更新",
				})
			},
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.PUT("/communities/:name", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					communityHandler.UpdateCommunity(c)
				})
			} else {
				router.PUT("/communities/:name", communityHandler.UpdateCommunity)
			}

			req, _ := http.NewRequest("PUT", "/communities/"+tt.communityName, strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.checkResponse != nil {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				tt.checkResponse(t, response)
			}
		})
	}
}

// =============================================================================
// DeleteCommunity Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_DeleteCommunity(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		userID         *uint
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:          "成功删除社区",
			communityName: "golang",
			userID:        func() *uint { id := uint(9); return &id }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("golang").Return(&domaincommunity.Community{
					ID:   12,
					Name: "golang",
				}, nil)
				cs.EXPECT().DeleteCommunity(uint(12), uint(9)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			communityName:  "golang",
			userID:         nil,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:          "社区不存在返回404",
			communityName: "missing",
			userID:        func() *uint { id := uint(9); return &id }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("missing").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "社区不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:          "无权限删除返回403",
			communityName: "golang",
			userID:        func() *uint { id := uint(9); return &id }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetCommunityByName("golang").Return(&domaincommunity.Community{
					ID:   12,
					Name: "golang",
				}, nil)
				cs.EXPECT().DeleteCommunity(uint(12), uint(9)).Return(&dto.ServiceError{
					Code:    dto.ErrCodeForbidden,
					Message: "无权限删除",
				})
			},
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.DELETE("/communities/:name", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					communityHandler.DeleteCommunity(c)
				})
			} else {
				router.DELETE("/communities/:name", communityHandler.DeleteCommunity)
			}

			req, _ := http.NewRequest("DELETE", "/communities/"+tt.communityName, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// GetCommunitySubscribers Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_GetCommunitySubscribers(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		queryParams    string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:          "成功获取订阅者列表",
			communityName: "golang",
			queryParams:   "?page=2&page_size=1&order_by=created_at&order_direction=asc&search=ali",
			setupMocks: func(cs *mocks.MockCommunityService) {
				users := []domaincommunity.UserSummary{
					{ID: 1, Username: "alice", Karma: 120},
				}
				cs.EXPECT().GetSubscribersWithQuery("golang", 2, 1, "created_at", "asc", "ali").Return(users, int64(3), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				user := data[0].(map[string]interface{})
				assert.Equal(t, "alice", user["username"])

				pagination := resp["pagination"].(map[string]interface{})
				assert.Equal(t, float64(3), pagination["total"])
				assert.Equal(t, float64(2), pagination["page"])
			},
		},
		{
			name:          "空订阅者列表",
			communityName: "golang",
			queryParams:   "",
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetSubscribersWithQuery("golang", 1, 10, "", "desc", "").Return([]domaincommunity.UserSummary{}, int64(0), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 0)
			},
		},
		{
			name:           "查询参数非法返回400",
			communityName:  "golang",
			queryParams:    "?page=invalid",
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()
			router.GET("/communities/:name/subscribers", communityHandler.GetCommunitySubscribers)

			req, _ := http.NewRequest("GET", "/communities/"+tt.communityName+"/subscribers"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.checkResponse != nil {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				tt.checkResponse(t, response)
			}
		})
	}
}

// =============================================================================
// UpdateSubscriptionSettings Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_UpdateSubscriptionSettings(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:          "成功更新订阅设置并解析静音时间",
			communityName: "golang",
			userID:        func() *uint { id := uint(5); return &id }(),
			requestBody:   `{"notification_enabled":false,"mute_until":"2026-01-02T03:04:05Z"}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().UpdateSubscriptionSettings(
					uint(5),
					"golang",
					false,
					mock.MatchedBy(func(ts *time.Time) bool {
						return ts != nil && ts.UTC().Format(time.RFC3339) == "2026-01-02T03:04:05Z"
					}),
				).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:          "默认通知开关为true",
			communityName: "golang",
			userID:        func() *uint { id := uint(5); return &id }(),
			requestBody:   `{}`,
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().UpdateSubscriptionSettings(uint(5), "golang", true, (*time.Time)(nil)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			communityName:  "golang",
			userID:         nil,
			requestBody:    `{"notification_enabled":true}`,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "静音时间格式错误返回400",
			communityName:  "golang",
			userID:         func() *uint { id := uint(5); return &id }(),
			requestBody:    `{"mute_until":"not-a-time"}`,
			setupMocks:     func(cs *mocks.MockCommunityService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.PUT("/communities/:name/subscription/settings", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					communityHandler.UpdateSubscriptionSettings(c)
				})
			} else {
				router.PUT("/communities/:name/subscription/settings", communityHandler.UpdateSubscriptionSettings)
			}

			req, _ := http.NewRequest("PUT", "/communities/"+tt.communityName+"/subscription/settings", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// GetSubscriptionStats Handler Tests - 表驱动测试
// =============================================================================

func TestCommunityHandler_GetSubscriptionStats(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:          "成功获取订阅统计",
			communityName: "golang",
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetSubscriptionStats("golang").Return(&domaincommunity.SubscriptionStats{
					SubscribersCount:  100,
					ActiveSubscribers: 80,
				}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, float64(100), data["total_subscribers"])
				assert.Equal(t, float64(80), data["active_subscribers"])
			},
		},
		{
			name:          "统计为空时返回success和nil data",
			communityName: "golang",
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetSubscriptionStats("golang").Return(nil, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				assert.Nil(t, resp["data"])
			},
		},
		{
			name:          "服务错误返回500",
			communityName: "golang",
			setupMocks: func(cs *mocks.MockCommunityService) {
				cs.EXPECT().GetSubscriptionStats("golang").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeInternal,
					Message: "统计失败",
				})
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockCommunityService)

			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()
			router.GET("/communities/:name/subscription/stats", communityHandler.GetSubscriptionStats)

			req, _ := http.NewRequest("GET", "/communities/"+tt.communityName+"/subscription/stats", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.checkResponse != nil {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				tt.checkResponse(t, response)
			}
		})
	}
}
