// Package handlers 帖子处理器单元测试
// 使用表驱动测试模式，遵循 Go 社区最佳实践
package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"greendit-server/internal/api/handlers"
	domaincommon "greendit-server/internal/domain/common"
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/dto"
	"greendit-server/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type postServiceAdapter struct {
	*mocks.MockPostService
}

func (p postServiceAdapter) CreatePost(ctx context.Context, input domainpost.CreateInput) (uint, error) {
	return p.MockPostService.CreatePost(input)
}

func (p postServiceAdapter) CreatePostWithTags(ctx context.Context, input domainpost.CreateInput, tagNames []string) (uint, error) {
	return p.MockPostService.CreatePostWithTags(input, tagNames)
}

func (p postServiceAdapter) GetPostByID(ctx context.Context, id uint, viewerID *uint) (*domainpost.Detail, error) {
	return p.MockPostService.GetPostByID(id, viewerID)
}

func (p postServiceAdapter) GetPosts(ctx context.Context, communityID *uint, userID *uint, sortBy string, limit int, cursor string, viewerID *uint) (*domaincommon.PaginatedListResult[domainpost.ListItem], error) {
	return p.MockPostService.GetPosts(communityID, userID, sortBy, limit, cursor, viewerID)
}

func (p postServiceAdapter) GetPostsWithQuery(ctx context.Context, communityID *uint, userID *uint, orderBy, orderDirection, search, timeRange string, page, limit int, viewerID *uint) ([]domainpost.ListItem, int64, error) {
	return p.MockPostService.GetPostsWithQuery(communityID, userID, orderBy, orderDirection, search, timeRange, page, limit, viewerID)
}

func (p postServiceAdapter) UpdatePost(ctx context.Context, postID uint, userID uint, updates map[string]interface{}) error {
	return p.MockPostService.UpdatePost(postID, userID, updates)
}

func (p postServiceAdapter) UpdatePostWithTags(ctx context.Context, postID uint, userID uint, updates map[string]interface{}, tagNames []string) error {
	return p.MockPostService.UpdatePostWithTags(postID, userID, updates, tagNames)
}

func (p postServiceAdapter) DeletePost(ctx context.Context, postID uint, userID uint) error {
	return p.MockPostService.DeletePost(postID, userID)
}

func (p postServiceAdapter) IncrementViewCount(ctx context.Context, postID uint) error {
	return p.MockPostService.IncrementViewCount(postID)
}

// =============================================================================
// GetPosts Handler Tests - 表驱动测试
// =============================================================================

func TestPostHandler_GetPosts(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		setupMocks     func(*mocks.MockPostService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功获取帖子列表",
			queryParams: "?page_size=10",
			setupMocks: func(ps *mocks.MockPostService) {
				posts := []domainpost.ListItem{
					{ID: 1, Title: "First Post", Score: 10},
					{ID: 2, Title: "Second Post", Score: 5},
				}
				result := &domaincommon.PaginatedListResult[domainpost.ListItem]{
					Data:    posts,
					HasMore: false,
				}
				ps.EXPECT().GetPosts(
					mock.Anything, // communityID
					mock.Anything, // userID
					mock.Anything, // orderBy
					mock.Anything, // pageSize
					mock.Anything, // cursor
					mock.Anything, // viewerID
				).Return(result, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data, ok := resp["data"].([]interface{})
				assert.True(t, ok, "response should have data array")
				assert.Len(t, data, 2, "should return 2 posts")
			},
		},
		{
			name:        "服务层错误返回500",
			queryParams: "",
			setupMocks: func(ps *mocks.MockPostService) {
				ps.EXPECT().GetPosts(
					mock.Anything, mock.Anything, mock.Anything,
					mock.Anything, mock.Anything, mock.Anything,
				).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeInternal,
					Message: "数据库错误",
				})
			},
			expectedStatus: http.StatusInternalServerError,
		},
		{
			name:        "空结果返回空数组",
			queryParams: "",
			setupMocks: func(ps *mocks.MockPostService) {
				result := &domaincommon.PaginatedListResult[domainpost.ListItem]{
					Data:    []domainpost.ListItem{},
					HasMore: false,
				}
				ps.EXPECT().GetPosts(
					mock.Anything, mock.Anything, mock.Anything,
					mock.Anything, mock.Anything, mock.Anything,
				).Return(result, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 0)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockPostService := mocks.NewMockPostService(t)

			tt.setupMocks(mockPostService)

			postHandler := handlers.NewPostHandler(postServiceAdapter{mockPostService})
			router := setupTestRouter()
			router.GET("/posts", postHandler.GetPosts)

			// Act
			req, _ := http.NewRequest("GET", "/posts"+tt.queryParams, nil)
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
// GetPost Handler Tests - 表驱动测试
// =============================================================================

func TestPostHandler_GetPost(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		setupMocks     func(*mocks.MockPostService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:   "成功获取帖子详情",
			postID: "1",
			setupMocks: func(ps *mocks.MockPostService) {
				expectedPost := &domainpost.Detail{
					ID:    1,
					Title: "Test Post",
					Score: 10,
				}
				// 精确验证PostID
				ps.EXPECT().GetPostByID(uint(1), mock.Anything).Return(expectedPost, nil)
				ps.EXPECT().IncrementViewCount(uint(1)).Return(nil).Maybe()
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, float64(1), data["id"])
				assert.Equal(t, "Test Post", data["title"])
			},
		},
		{
			name:   "帖子不存在返回404",
			postID: "999",
			setupMocks: func(ps *mocks.MockPostService) {
				ps.EXPECT().GetPostByID(uint(999), mock.Anything).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "帖子不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "无效ID返回400",
			postID:         "invalid",
			setupMocks:     func(ps *mocks.MockPostService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockPostService := mocks.NewMockPostService(t)

			tt.setupMocks(mockPostService)

			postHandler := handlers.NewPostHandler(postServiceAdapter{mockPostService})
			router := setupTestRouter()
			router.GET("/posts/:id", postHandler.GetPost)

			// Act
			req, _ := http.NewRequest("GET", "/posts/"+tt.postID, nil)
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
// CreatePost Handler Tests - 表驱动测试
// =============================================================================

func TestPostHandler_CreatePost(t *testing.T) {
	tests := []struct {
		name           string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockPostService)
		expectedStatus int
	}{
		{
			name:        "成功创建帖子",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"title":"New Post","content_blocks":[{"type":"text","content":"Post content"}],"community_id":1}`,
			setupMocks: func(ps *mocks.MockPostService) {
				// 验证调用 CreatePostWithTags
				ps.EXPECT().CreatePostWithTags(
					mock.MatchedBy(func(input domainpost.CreateInput) bool {
						return input.Title == "New Post" &&
							input.CommunityID == uint(1) &&
							input.UserID == uint(1)
					}),
					mock.Anything, // tags
				).Return(uint(1), nil)
				ps.EXPECT().GetPostByID(uint(1), mock.Anything).Return(&domainpost.Detail{ID: 1, Title: "New Post"}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "未认证返回401",
			userID:         nil,
			requestBody:    `{"title":"New Post","content_blocks":[{"type":"text","content":"Content"}],"community_id":1}`,
			setupMocks:     func(ps *mocks.MockPostService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "缺少标题返回400",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{"content_blocks":[{"type":"text","content":"Content"}],"community_id":1}`,
			setupMocks:     func(ps *mocks.MockPostService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "缺少内容块返回400",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{"title":"New Post","community_id":1}`,
			setupMocks:     func(ps *mocks.MockPostService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "空内容块数组返回400",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{"title":"New Post","content_blocks":[],"community_id":1}`,
			setupMocks:     func(ps *mocks.MockPostService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockPostService := mocks.NewMockPostService(t)

			tt.setupMocks(mockPostService)

			postHandler := handlers.NewPostHandler(postServiceAdapter{mockPostService})
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/posts", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					postHandler.CreatePost(c)
				})
			} else {
				router.POST("/posts", postHandler.CreatePost)
			}

			// Act
			req, _ := http.NewRequest("POST", "/posts", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// UpdatePost Handler Tests - 表驱动测试
// =============================================================================

func TestPostHandler_UpdatePost(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockPostService)
		expectedStatus int
	}{
		{
			name:        "成功更新帖子",
			postID:      "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"title":"Updated Title"}`,
			setupMocks: func(ps *mocks.MockPostService) {
				updatedPost := &domainpost.Detail{ID: 1, Title: "Updated Title"}
				// 精确验证参数
				ps.EXPECT().UpdatePost(uint(1), uint(1), mock.Anything).Return(nil)
				ps.EXPECT().GetPostByID(uint(1), mock.Anything).Return(updatedPost, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			postID:         "1",
			userID:         nil,
			requestBody:    `{"title":"Updated Title"}`,
			setupMocks:     func(ps *mocks.MockPostService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "无权修改返回403",
			postID:      "1",
			userID:      func() *uint { id := uint(2); return &id }(),
			requestBody: `{"title":"Updated Title"}`,
			setupMocks: func(ps *mocks.MockPostService) {
				ps.EXPECT().UpdatePost(uint(1), uint(2), mock.Anything).Return(&dto.ServiceError{
					Code:    dto.ErrCodeForbidden,
					Message: "无权修改此帖子",
				})
			},
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockPostService := mocks.NewMockPostService(t)

			tt.setupMocks(mockPostService)

			postHandler := handlers.NewPostHandler(postServiceAdapter{mockPostService})
			router := setupTestRouter()

			if tt.userID != nil {
				router.PUT("/posts/:id", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					postHandler.UpdatePost(c)
				})
			} else {
				router.PUT("/posts/:id", postHandler.UpdatePost)
			}

			// Act
			req, _ := http.NewRequest("PUT", "/posts/"+tt.postID, strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// DeletePost Handler Tests - 表驱动测试
// =============================================================================

func TestPostHandler_DeletePost(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		userID         *uint
		setupMocks     func(*mocks.MockPostService)
		expectedStatus int
	}{
		{
			name:   "成功删除帖子",
			postID: "1",
			userID: func() *uint { id := uint(1); return &id }(),
			setupMocks: func(ps *mocks.MockPostService) {
				ps.EXPECT().DeletePost(uint(1), uint(1)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			postID:         "1",
			userID:         nil,
			setupMocks:     func(ps *mocks.MockPostService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:   "帖子不存在返回404",
			postID: "999",
			userID: func() *uint { id := uint(1); return &id }(),
			setupMocks: func(ps *mocks.MockPostService) {
				ps.EXPECT().DeletePost(uint(999), uint(1)).Return(&dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "帖子不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:   "无权删除返回403",
			postID: "1",
			userID: func() *uint { id := uint(2); return &id }(),
			setupMocks: func(ps *mocks.MockPostService) {
				ps.EXPECT().DeletePost(uint(1), uint(2)).Return(&dto.ServiceError{
					Code:    dto.ErrCodeForbidden,
					Message: "无权删除此帖子",
				})
			},
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			mockPostService := mocks.NewMockPostService(t)

			tt.setupMocks(mockPostService)

			postHandler := handlers.NewPostHandler(postServiceAdapter{mockPostService})
			router := setupTestRouter()

			if tt.userID != nil {
				router.DELETE("/posts/:id", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					postHandler.DeletePost(c)
				})
			} else {
				router.DELETE("/posts/:id", postHandler.DeletePost)
			}

			// Act
			req, _ := http.NewRequest("DELETE", "/posts/"+tt.postID, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestPostHandler_RequireServiceUnavailable(t *testing.T) {
	postHandler := handlers.NewPostHandler(nil)
	router := setupTestRouter()
	router.GET("/posts/:id", postHandler.GetPost)

	req, _ := http.NewRequest("GET", "/posts/1", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
