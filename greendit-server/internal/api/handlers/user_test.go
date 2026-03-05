// Package handlers 用户处理器单元测试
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
	domaincomment "greendit-server/internal/domain/comment"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/dto"
	"greendit-server/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type userServiceAdapter struct {
	*mocks.MockUserService
}

func (u userServiceAdapter) GetUserByUsername(ctx context.Context, username string) (*domainuser.Profile, error) {
	return u.MockUserService.GetUserByUsername(username)
}

func (u userServiceAdapter) GetUserByID(ctx context.Context, id uint) (*domainuser.Profile, error) {
	return u.MockUserService.GetUserByID(id)
}

func (u userServiceAdapter) IsSystemAdmin(ctx context.Context, userID uint) (bool, error) {
	return u.MockUserService.IsSystemAdmin(userID)
}

func (u userServiceAdapter) UpdateProfile(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error) {
	return u.MockUserService.UpdateProfile(userID, updates)
}

func (u userServiceAdapter) UpdatePrivacySettings(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error) {
	return u.MockUserService.UpdatePrivacySettings(userID, req)
}

func (u userServiceAdapter) GetUserPosts(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return u.MockUserService.GetUserPosts(username, page, limit)
}

func (u userServiceAdapter) GetUserPostsWithQuery(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error) {
	return u.MockUserService.GetUserPostsWithQuery(username, page, limit, orderBy, orderDirection, search)
}

func (u userServiceAdapter) GetUserComments(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error) {
	return u.MockUserService.GetUserComments(username, page, limit)
}

func (u userServiceAdapter) GetSavedPosts(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error) {
	return u.MockUserService.GetSavedPosts(username, currentUserID, page, limit)
}

func (u userServiceAdapter) GetUserOwnedCommunities(ctx context.Context, username string) ([]domaincommunity.Community, error) {
	return u.MockUserService.GetUserOwnedCommunities(username)
}

func (u userServiceAdapter) UpdateLastActiveAt(ctx context.Context, userID uint) error {
	return u.MockUserService.UpdateLastActiveAt(userID)
}

func (u userServiceAdapter) SavePost(ctx context.Context, userID, postID uint) error {
	return u.MockUserService.SavePost(userID, postID)
}

func (u userServiceAdapter) UnsavePost(ctx context.Context, userID, postID uint) error {
	return u.MockUserService.UnsavePost(userID, postID)
}

func (u userServiceAdapter) IsPostSaved(ctx context.Context, userID, postID uint) (bool, error) {
	return u.MockUserService.IsPostSaved(userID, postID)
}

func (u userServiceAdapter) BatchCheckPostsSaved(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error) {
	return u.MockUserService.BatchCheckPostsSaved(userID, postIDs)
}

func (u userServiceAdapter) FollowUser(ctx context.Context, followerID, followingID uint) error {
	return u.MockUserService.FollowUser(followerID, followingID)
}

func (u userServiceAdapter) UnfollowUser(ctx context.Context, followerID, followingID uint) error {
	return u.MockUserService.UnfollowUser(followerID, followingID)
}

func (u userServiceAdapter) IsFollowing(ctx context.Context, followerID, followingID uint) (bool, error) {
	return u.MockUserService.IsFollowing(followerID, followingID)
}

func (u userServiceAdapter) GetFollowers(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	return u.MockUserService.GetFollowers(username, page, limit)
}

func (u userServiceAdapter) GetFollowing(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	return u.MockUserService.GetFollowing(username, page, limit)
}

func (u userServiceAdapter) GetFollowStats(ctx context.Context, userID uint) (*domainuser.FollowStats, error) {
	return u.MockUserService.GetFollowStats(userID)
}

func (u userServiceAdapter) UpdateFollowCounts(ctx context.Context, userID uint) error {
	return u.MockUserService.UpdateFollowCounts(userID)
}

// =============================================================================
// GetUser Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_GetUser(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:     "成功获取用户信息",
			username: "testuser",
			setupMocks: func(us *mocks.MockUserService) {
				expectedUser := &domainuser.Profile{
					Username: "testuser",
					Email:    "test@example.com",
					Bio:      "Test bio",
				}
				expectedUser.ID = 1

				// 精确验证User名
				us.EXPECT().GetUserByUsername("testuser").Return(expectedUser, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, "testuser", data["username"])
			},
		},
		{
			name:     "用户不存在返回404",
			username: "nonexistent",
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().GetUserByUsername("nonexistent").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "用户不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)

			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()
			router.GET("/users/:username", userHandler.GetUser)

			req, _ := http.NewRequest("GET", "/users/"+tt.username, nil)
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
// UpdateProfile Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_UpdateProfile(t *testing.T) {
	tests := []struct {
		name           string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
	}{
		{
			name:        "成功更新用户资料",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"bio":"Updated bio"}`,
			setupMocks: func(us *mocks.MockUserService) {
				updatedUser := &domainuser.Profile{Username: "testuser", Bio: "Updated bio"}
				updatedUser.ID = 1
				us.EXPECT().UpdateProfile(uint(1), mock.Anything).Return(updatedUser, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			userID:         nil,
			requestBody:    `{"bio":"Updated bio"}`,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)

			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.PUT("/users/profile", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					userHandler.UpdateProfile(c)
				})
			} else {
				router.PUT("/users/profile", userHandler.UpdateProfile)
			}

			req, _ := http.NewRequest("PUT", "/users/profile", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// SavePost / UnsavePost Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_SavePost(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		userID         *uint
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
	}{
		{
			name:   "成功收藏帖子",
			postID: "100",
			userID: func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				// 精确验证参数
				us.EXPECT().SavePost(uint(1), uint(100)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			postID:         "100",
			userID:         nil,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:   "帖子已收藏返回409",
			postID: "100",
			userID: func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().SavePost(uint(1), uint(100)).Return(&dto.ServiceError{
					Code:    dto.ErrCodeDuplicate,
					Message: "已收藏过这个帖子",
				})
			},
			expectedStatus: http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)

			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/users/posts/:id/save", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					userHandler.SavePost(c)
				})
			} else {
				router.POST("/users/posts/:id/save", userHandler.SavePost)
			}

			req, _ := http.NewRequest("POST", "/users/posts/"+tt.postID+"/save", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestUserHandler_UnsavePost(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		userID         *uint
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
	}{
		{
			name:   "成功取消收藏",
			postID: "100",
			userID: func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().UnsavePost(uint(1), uint(100)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			postID:         "100",
			userID:         nil,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)

			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.DELETE("/users/posts/:id/unsave", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					userHandler.UnsavePost(c)
				})
			} else {
				router.DELETE("/users/posts/:id/unsave", userHandler.UnsavePost)
			}

			req, _ := http.NewRequest("DELETE", "/users/posts/"+tt.postID+"/unsave", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// Follow / Unfollow Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_FollowUser(t *testing.T) {
	tests := []struct {
		name           string
		targetUsername string
		userID         *uint
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
	}{
		{
			name:           "成功关注用户",
			targetUsername: "targetuser",
			userID:         func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				targetUser := &domainuser.Profile{Username: "targetuser"}
				targetUser.ID = 2

				us.EXPECT().GetUserByUsername("targetuser").Return(targetUser, nil)
				// 精确验证关注参数
				us.EXPECT().FollowUser(uint(1), uint(2)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			targetUsername: "targetuser",
			userID:         nil,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "目标用户不存在返回404",
			targetUsername: "nonexistent",
			userID:         func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().GetUserByUsername("nonexistent").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "用户不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)

			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/users/:username/follow", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					userHandler.FollowUser(c)
				})
			} else {
				router.POST("/users/:username/follow", userHandler.FollowUser)
			}

			req, _ := http.NewRequest("POST", "/users/"+tt.targetUsername+"/follow", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestUserHandler_UnfollowUser(t *testing.T) {
	tests := []struct {
		name           string
		targetUsername string
		userID         *uint
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
	}{
		{
			name:           "成功取消关注",
			targetUsername: "targetuser",
			userID:         func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				targetUser := &domainuser.Profile{Username: "targetuser"}
				targetUser.ID = 2

				us.EXPECT().GetUserByUsername("targetuser").Return(targetUser, nil)
				us.EXPECT().UnfollowUser(uint(1), uint(2)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			targetUsername: "targetuser",
			userID:         nil,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)

			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/users/:username/unfollow", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					userHandler.UnfollowUser(c)
				})
			} else {
				router.POST("/users/:username/unfollow", userHandler.UnfollowUser)
			}

			req, _ := http.NewRequest("POST", "/users/"+tt.targetUsername+"/unfollow", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// CheckFollowStatus Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_CheckFollowStatus(t *testing.T) {
	tests := []struct {
		name           string
		targetUsername string
		userID         *uint
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		isFollowing    bool
	}{
		{
			name:           "已关注用户",
			targetUsername: "targetuser",
			userID:         func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				targetUser := &domainuser.Profile{Username: "targetuser"}
				targetUser.ID = 2

				us.EXPECT().GetUserByUsername("targetuser").Return(targetUser, nil)
				us.EXPECT().IsFollowing(uint(1), uint(2)).Return(true, nil)
			},
			expectedStatus: http.StatusOK,
			isFollowing:    true,
		},
		{
			name:           "未关注用户",
			targetUsername: "targetuser",
			userID:         func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				targetUser := &domainuser.Profile{Username: "targetuser"}
				targetUser.ID = 2

				us.EXPECT().GetUserByUsername("targetuser").Return(targetUser, nil)
				us.EXPECT().IsFollowing(uint(1), uint(2)).Return(false, nil)
			},
			expectedStatus: http.StatusOK,
			isFollowing:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)

			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			router.GET("/users/:username/follow", func(c *gin.Context) {
				c.Set("user_id", *tt.userID)
				userHandler.CheckFollowStatus(c)
			})

			req, _ := http.NewRequest("GET", "/users/"+tt.targetUsername+"/follow", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			data := response["data"].(map[string]interface{})
			assert.Equal(t, tt.isFollowing, data["is_following"])
		})
	}
}

// =============================================================================
// GetUserPosts / GetUserComments / GetSavedPosts Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_GetUserPosts(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		queryParams    string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功获取用户帖子",
			username:    "testuser",
			queryParams: "?page=2&page_size=5&order_by=created_at&order_direction=asc&search=go",
			setupMocks: func(us *mocks.MockUserService) {
				posts := []domainpost.ListItem{
					{ID: 11, Title: "Go Tips", Summary: "tips"},
				}
				us.EXPECT().GetUserPostsWithQuery("testuser", 2, 5, "created_at", "asc", "go").Return(posts, int64(9), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				post := data[0].(map[string]interface{})
				assert.Equal(t, "Go Tips", post["title"])
			},
		},
		{
			name:           "查询参数非法返回400",
			username:       "testuser",
			queryParams:    "?page=bad",
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()
			router.GET("/users/:username/posts", userHandler.GetUserPosts)

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/posts"+tt.queryParams, nil)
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

func TestUserHandler_GetUserComments(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		queryParams    string
		viewerID       *uint
		setupMocks     func(*mocks.MockUserService, *mocks.MockCommentService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功获取用户评论并注入投票状态",
			username:    "testuser",
			queryParams: "?page=1&limit=10",
			viewerID:    func() *uint { id := uint(9); return &id }(),
			setupMocks: func(us *mocks.MockUserService, cs *mocks.MockCommentService) {
				comments := []domaincomment.View{
					{ID: 21, Content: "nice post", UserID: 2, PostID: 11},
				}
				us.EXPECT().GetUserComments("testuser", 1, 10).Return(comments, int64(1), nil)
				cs.EXPECT().BatchCheckCommentsVoteStatus(uint(9), []uint{21}).Return(map[uint]int{21: 1}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				comment := data[0].(map[string]interface{})
				assert.Equal(t, float64(1), comment["user_vote"])
			},
		},
		{
			name:        "评论查询失败返回500",
			username:    "testuser",
			queryParams: "",
			setupMocks: func(us *mocks.MockUserService, cs *mocks.MockCommentService) {
				us.EXPECT().GetUserComments("testuser", 1, 10).Return(nil, int64(0), &dto.ServiceError{
					Code:    dto.ErrCodeInternal,
					Message: "查询失败",
				})
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			mockCommentService := mocks.NewMockCommentService(t)
			tt.setupMocks(mockUserService, mockCommentService)

			userHandler := handlers.NewUserHandler(
				userServiceAdapter{mockUserService},
				commentServiceAdapter{mockCommentService},
				nil,
			)
			router := setupTestRouter()
			if tt.viewerID != nil {
				router.GET("/users/:username/comments", func(c *gin.Context) {
					c.Set("user_id", *tt.viewerID)
					userHandler.GetUserComments(c)
				})
			} else {
				router.GET("/users/:username/comments", userHandler.GetUserComments)
			}

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/comments"+tt.queryParams, nil)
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

func TestUserHandler_GetSavedPosts(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		queryParams    string
		viewerID       *uint
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "登录用户查看收藏帖子",
			username:    "testuser",
			queryParams: "?page=1&limit=5",
			viewerID:    func() *uint { id := uint(8); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				posts := []domainpost.ListItem{{ID: 100, Title: "Saved Post"}}
				us.EXPECT().GetSavedPosts("testuser", uint(8), 1, 5).Return(posts, int64(1), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				post := data[0].(map[string]interface{})
				assert.Equal(t, "Saved Post", post["title"])
			},
		},
		{
			name:        "匿名用户查看收藏帖子",
			username:    "testuser",
			queryParams: "",
			viewerID:    nil,
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().GetSavedPosts("testuser", uint(0), 1, 10).Return([]domainpost.ListItem{}, int64(0), nil)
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
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()
			if tt.viewerID != nil {
				router.GET("/users/:username/saved", func(c *gin.Context) {
					c.Set("user_id", *tt.viewerID)
					userHandler.GetSavedPosts(c)
				})
			} else {
				router.GET("/users/:username/saved", userHandler.GetSavedPosts)
			}

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/saved"+tt.queryParams, nil)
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
// User Communities / Subscriptions Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_GetUserOwnedCommunities(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:     "成功获取用户创建的社区",
			username: "owner",
			setupMocks: func(us *mocks.MockUserService) {
				communities := []domaincommunity.Community{
					{ID: 1, Name: "golang", Title: "Go", Subscribers: 10},
				}
				us.EXPECT().GetUserOwnedCommunities("owner").Return(communities, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				comm := data[0].(map[string]interface{})
				assert.Equal(t, "golang", comm["name"])
			},
		},
		{
			name:     "用户不存在返回404",
			username: "missing",
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().GetUserOwnedCommunities("missing").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "用户不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()
			router.GET("/users/:username/owned-comm", userHandler.GetUserOwnedCommunities)

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/owned-comm", nil)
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

func TestUserHandler_GetUserSubscriptions(t *testing.T) {
	tests := []struct {
		name              string
		username          string
		queryParams       string
		viewerID          *uint
		withCommunityMock bool
		setupMocks        func(*mocks.MockUserService, *mocks.MockCommunityService)
		expectedStatus    int
		checkResponse     func(*testing.T, map[string]interface{})
	}{
		{
			name:              "成功获取用户订阅社区",
			username:          "testuser",
			queryParams:       "?page=1&limit=2",
			viewerID:          func() *uint { id := uint(8); return &id }(),
			withCommunityMock: true,
			setupMocks: func(us *mocks.MockUserService, cs *mocks.MockCommunityService) {
				user := &domainuser.Profile{Username: "testuser"}
				user.ID = 10
				us.EXPECT().GetUserByUsername("testuser").Return(user, nil)
				communities := []domaincommunity.Community{
					{ID: 1, Name: "golang", Title: "Go"},
				}
				cs.EXPECT().GetUserSubscriptions(uint(10), 1, 2).Return(communities, int64(1), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				comm := data[0].(map[string]interface{})
				assert.Equal(t, true, comm["is_subscribed"])
			},
		},
		{
			name:              "未认证返回401",
			username:          "testuser",
			queryParams:       "",
			viewerID:          nil,
			withCommunityMock: false,
			setupMocks:        func(us *mocks.MockUserService, cs *mocks.MockCommunityService) {},
			expectedStatus:    http.StatusUnauthorized,
		},
		{
			name:              "社区服务缺失返回500",
			username:          "testuser",
			queryParams:       "",
			viewerID:          func() *uint { id := uint(8); return &id }(),
			withCommunityMock: false,
			setupMocks: func(us *mocks.MockUserService, cs *mocks.MockCommunityService) {
				user := &domainuser.Profile{Username: "testuser"}
				user.ID = 10
				us.EXPECT().GetUserByUsername("testuser").Return(user, nil)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockUserService, mockCommunityService)

			var communitySvc interface{}
			if tt.withCommunityMock {
				communitySvc = communityServiceAdapter{mockCommunityService}
			}

			var userHandler *handlers.UserHandler
			if communitySvc != nil {
				userHandler = handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, communitySvc.(communityServiceAdapter))
			} else {
				userHandler = handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			}

			router := setupTestRouter()
			if tt.viewerID != nil {
				router.GET("/users/:username/subscriptions", func(c *gin.Context) {
					c.Set("user_id", *tt.viewerID)
					userHandler.GetUserSubscriptions(c)
				})
			} else {
				router.GET("/users/:username/subscriptions", userHandler.GetUserSubscriptions)
			}

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/subscriptions"+tt.queryParams, nil)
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
// UpdatePrivacySettings / CheckPostSaved Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_UpdatePrivacySettings(t *testing.T) {
	tests := []struct {
		name           string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功更新隐私设置",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"show_email":true,"is_saved_posts_public":false}`,
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().UpdatePrivacySettings(
					uint(1),
					mock.MatchedBy(func(req *domainuser.PrivacySettingsUpdate) bool {
						return req != nil &&
							req.ShowEmail != nil && *req.ShowEmail &&
							req.IsSavedPostsPublic != nil && !*req.IsSavedPostsPublic
					}),
				).Return(&domainuser.Profile{
					ID:       1,
					Username: "testuser",
					Email:    "test@example.com",
					PrivacySettings: domainuser.PrivacySettings{
						ShowEmail:          true,
						IsSavedPostsPublic: false,
					},
				}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, "test@example.com", data["email"])
				_, hasPrivacy := data["privacy_settings"]
				assert.Equal(t, true, hasPrivacy)
			},
		},
		{
			name:           "未认证返回401",
			userID:         nil,
			requestBody:    `{"show_email":true}`,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "请求体格式错误返回400",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{"show_email":`,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.PUT("/users/privacy", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					userHandler.UpdatePrivacySettings(c)
				})
			} else {
				router.PUT("/users/privacy", userHandler.UpdatePrivacySettings)
			}

			req, _ := http.NewRequest("PUT", "/users/privacy", strings.NewReader(tt.requestBody))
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

func TestUserHandler_CheckPostSaved(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		userID         *uint
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:   "成功获取收藏状态",
			postID: "101",
			userID: func() *uint { id := uint(1); return &id }(),
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().IsPostSaved(uint(1), uint(101)).Return(true, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, float64(101), data["post_id"])
				assert.Equal(t, true, data["is_saved"])
			},
		},
		{
			name:           "帖子ID非法返回400",
			postID:         "bad",
			userID:         func() *uint { id := uint(1); return &id }(),
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "未认证返回401",
			postID:         "101",
			userID:         nil,
			setupMocks:     func(us *mocks.MockUserService) {},
			expectedStatus: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.GET("/users/posts/:id/saved", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					userHandler.CheckPostSaved(c)
				})
			} else {
				router.GET("/users/posts/:id/saved", userHandler.CheckPostSaved)
			}

			req, _ := http.NewRequest("GET", "/users/posts/"+tt.postID+"/saved", nil)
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
// Followers / Following / Stats Handler Tests - 表驱动测试
// =============================================================================

func TestUserHandler_GetFollowers(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		queryParams    string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功获取粉丝列表",
			username:    "testuser",
			queryParams: "?page=1&limit=2",
			setupMocks: func(us *mocks.MockUserService) {
				users := []domainuser.Summary{
					{ID: 2, Username: "follower1", Karma: 10},
				}
				us.EXPECT().GetFollowers("testuser", 1, 2).Return(users, int64(1), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				user := data[0].(map[string]interface{})
				assert.Equal(t, "follower1", user["username"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()
			router.GET("/users/:username/followers", userHandler.GetFollowers)

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/followers"+tt.queryParams, nil)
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

func TestUserHandler_GetFollowing(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		queryParams    string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功获取关注列表",
			username:    "testuser",
			queryParams: "?page=1&limit=2",
			setupMocks: func(us *mocks.MockUserService) {
				users := []domainuser.Summary{
					{ID: 3, Username: "following1", Karma: 99},
				}
				us.EXPECT().GetFollowing("testuser", 1, 2).Return(users, int64(1), nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].([]interface{})
				assert.Len(t, data, 1)
				user := data[0].(map[string]interface{})
				assert.Equal(t, "following1", user["username"])
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()
			router.GET("/users/:username/following", userHandler.GetFollowing)

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/following"+tt.queryParams, nil)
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

func TestUserHandler_GetFollowStats(t *testing.T) {
	tests := []struct {
		name           string
		username       string
		setupMocks     func(*mocks.MockUserService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:     "成功获取关注统计",
			username: "testuser",
			setupMocks: func(us *mocks.MockUserService) {
				user := &domainuser.Profile{Username: "testuser"}
				user.ID = 2
				us.EXPECT().GetUserByUsername("testuser").Return(user, nil)
				us.EXPECT().GetFollowStats(uint(2)).Return(&domainuser.FollowStats{
					FollowersCount: 12,
					FollowingCount: 8,
				}, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, float64(12), data["followers_count"])
				assert.Equal(t, float64(8), data["following_count"])
			},
		},
		{
			name:     "用户不存在返回404",
			username: "missing",
			setupMocks: func(us *mocks.MockUserService) {
				us.EXPECT().GetUserByUsername("missing").Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "用户不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUserService := mocks.NewMockUserService(t)
			tt.setupMocks(mockUserService)

			userHandler := handlers.NewUserHandler(userServiceAdapter{mockUserService}, nil, nil)
			router := setupTestRouter()
			router.GET("/users/:username/follow-stats", userHandler.GetFollowStats)

			req, _ := http.NewRequest("GET", "/users/"+tt.username+"/follow-stats", nil)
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

func TestUserHandler_RequireServiceUnavailable(t *testing.T) {
	userHandler := handlers.NewUserHandler(nil, nil, nil)
	router := setupTestRouter()
	router.GET("/users/:username/followers", userHandler.GetFollowers)

	req, _ := http.NewRequest("GET", "/users/testuser/followers", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	assert.Equal(t, "User service unavailable", response["message"])
}
