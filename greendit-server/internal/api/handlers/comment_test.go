// Package handlers 评论处理器单元测试
// 使用表驱动测试模式，遵循 Go 社区最佳实践
package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"greendit-server/internal/api/handlers"
	domaincomment "greendit-server/internal/domain/comment"
	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/dto"
	"greendit-server/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type commentServiceAdapter struct {
	*mocks.MockCommentService
}

func (c commentServiceAdapter) CreateComment(ctx context.Context, input domaincomment.CreateInput) (uint, error) {
	return c.MockCommentService.CreateComment(input)
}

func (c commentServiceAdapter) GetCommentByID(ctx context.Context, id uint) (*domaincomment.View, error) {
	return c.MockCommentService.GetCommentByID(id)
}

func (c commentServiceAdapter) GetCommentsByPostID(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error) {
	return c.MockCommentService.GetCommentsByPostID(postID, page, limit)
}

func (c commentServiceAdapter) GetCommentsByPostIDWithQuery(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error) {
	return c.MockCommentService.GetCommentsByPostIDWithQuery(postID, page, limit, orderBy, orderDirection, search, viewerID)
}

func (c commentServiceAdapter) UpdateComment(ctx context.Context, commentID uint, userID uint, content string) error {
	return c.MockCommentService.UpdateComment(commentID, userID, content)
}

func (c commentServiceAdapter) DeleteComment(ctx context.Context, commentID uint, userID uint) error {
	return c.MockCommentService.DeleteComment(commentID, userID)
}

func (c commentServiceAdapter) BatchCheckCommentsVoteStatus(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error) {
	return c.MockCommentService.BatchCheckCommentsVoteStatus(userID, commentIDs)
}

type voteServiceAdapter struct {
	*mocks.MockVoteService
}

func (v voteServiceAdapter) VotePost(ctx context.Context, userID, postID uint, voteType int) (*domainvote.Result, error) {
	return v.MockVoteService.VotePost(userID, postID, voteType)
}

func (v voteServiceAdapter) VoteComment(ctx context.Context, userID, commentID uint, voteType int) (*domainvote.Result, error) {
	return v.MockVoteService.VoteComment(userID, commentID, voteType)
}

func (v voteServiceAdapter) GetUserVoteOnPost(ctx context.Context, userID, postID uint) (domainvote.UserVoteStatus, error) {
	return v.MockVoteService.GetUserVoteOnPost(userID, postID)
}

func (v voteServiceAdapter) GetUserVoteOnComment(ctx context.Context, userID, commentID uint) (domainvote.UserVoteStatus, error) {
	return v.MockVoteService.GetUserVoteOnComment(userID, commentID)
}

func (v voteServiceAdapter) BatchGetUserVotesOnPosts(ctx context.Context, userID uint, postIDs []uint) (map[uint]domainvote.UserVoteStatus, error) {
	return v.MockVoteService.BatchGetUserVotesOnPosts(userID, postIDs)
}

func (v voteServiceAdapter) RemoveVote(ctx context.Context, userID uint, postID, commentID *uint) error {
	return v.MockVoteService.RemoveVote(userID, postID, commentID)
}

func (v voteServiceAdapter) Shutdown(ctx context.Context) error {
	return v.MockVoteService.Shutdown()
}

// =============================================================================
// GetComments Handler Tests - 表驱动测试
// =============================================================================

func TestCommentHandler_GetComments(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		queryParams    string
		setupMocks     func(*mocks.MockCommentService)
		expectedStatus int
	}{
		{
			name:        "成功获取评论列表",
			postID:      "1",
			queryParams: "?page=1&page_size=10",
			setupMocks: func(cs *mocks.MockCommentService) {
				comments := []domaincomment.View{
					{ID: 1, Content: "Comment 1", Score: 5},
					{ID: 2, Content: "Comment 2", Score: 3},
				}
				cs.EXPECT().GetCommentsByPostIDWithQuery(
					uint(1),       // postID - 精确匹配
					mock.Anything, // page
					mock.Anything, // pageSize
					mock.Anything, // orderBy
					mock.Anything, // orderDirection
					mock.Anything, // search
					mock.Anything, // viewerID
				).Return(comments, int64(2), nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "空评论列表",
			postID:      "1",
			queryParams: "",
			setupMocks: func(cs *mocks.MockCommentService) {
				cs.EXPECT().GetCommentsByPostIDWithQuery(
					uint(1), mock.Anything, mock.Anything,
					mock.Anything, mock.Anything, mock.Anything, mock.Anything,
				).Return([]domaincomment.View{}, int64(0), nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "无效帖子ID返回400",
			postID:         "invalid",
			queryParams:    "",
			setupMocks:     func(cs *mocks.MockCommentService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommentService := mocks.NewMockCommentService(t)

			tt.setupMocks(mockCommentService)

			commentHandler := handlers.NewCommentHandler(commentServiceAdapter{mockCommentService}, nil)
			router := setupTestRouter()
			router.GET("/posts/:id/comments", commentHandler.GetComments)

			req, _ := http.NewRequest("GET", "/posts/"+tt.postID+"/comments"+tt.queryParams, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// CreateComment Handler Tests - 表驱动测试
// =============================================================================

func TestCommentHandler_CreateComment(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockCommentService, *mocks.MockVoteService)
		expectedStatus int
	}{
		{
			name:        "成功创建评论",
			postID:      "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"content":"New comment"}`,
			setupMocks: func(cs *mocks.MockCommentService, vs *mocks.MockVoteService) {
				createdComment := &domaincomment.View{ID: 1, Content: "New comment"}

				// 验证创建评论被调用
				cs.EXPECT().CreateComment(mock.MatchedBy(func(input domaincomment.CreateInput) bool {
					return input.Content == "New comment" && input.PostID == uint(1) && input.UserID == uint(1)
				})).Return(uint(1), nil)
				cs.EXPECT().GetCommentByID(mock.Anything).Return(createdComment, nil)
				vs.EXPECT().GetUserVoteOnComment(uint(1), mock.Anything).Return(domainvote.UserVoteNone, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "未认证返回401",
			postID:         "1",
			userID:         nil,
			requestBody:    `{"content":"New comment"}`,
			setupMocks:     func(cs *mocks.MockCommentService, vs *mocks.MockVoteService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "空内容返回400",
			postID:         "1",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{"content":""}`,
			setupMocks:     func(cs *mocks.MockCommentService, vs *mocks.MockVoteService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "无内容字段返回400",
			postID:         "1",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{}`,
			setupMocks:     func(cs *mocks.MockCommentService, vs *mocks.MockVoteService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommentService := mocks.NewMockCommentService(t)
			mockVoteService := mocks.NewMockVoteService(t)

			tt.setupMocks(mockCommentService, mockVoteService)

			commentHandler := handlers.NewCommentHandler(commentServiceAdapter{mockCommentService}, voteServiceAdapter{mockVoteService})
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/posts/:id/comments", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					commentHandler.CreateComment(c)
				})
			} else {
				router.POST("/posts/:id/comments", commentHandler.CreateComment)
			}

			req, _ := http.NewRequest("POST", "/posts/"+tt.postID+"/comments", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// UpdateComment Handler Tests - 表驱动测试
// =============================================================================

func TestCommentHandler_UpdateComment(t *testing.T) {
	tests := []struct {
		name           string
		commentID      string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockCommentService)
		expectedStatus int
	}{
		{
			name:        "成功更新评论",
			commentID:   "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"content":"Updated content"}`,
			setupMocks: func(cs *mocks.MockCommentService) {
				updatedComment := &domaincomment.View{ID: 1, Content: "Updated content"}

				// 精确验证参数
				cs.EXPECT().UpdateComment(uint(1), uint(1), "Updated content").Return(nil)
				cs.EXPECT().GetCommentByID(uint(1)).Return(updatedComment, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			commentID:      "1",
			userID:         nil,
			requestBody:    `{"content":"Updated content"}`,
			setupMocks:     func(cs *mocks.MockCommentService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "无权修改返回403",
			commentID:   "1",
			userID:      func() *uint { id := uint(2); return &id }(),
			requestBody: `{"content":"Updated content"}`,
			setupMocks: func(cs *mocks.MockCommentService) {
				cs.EXPECT().UpdateComment(uint(1), uint(2), "Updated content").Return(&dto.ServiceError{
					Code:    dto.ErrCodeForbidden,
					Message: "无权修改此评论",
				})
			},
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommentService := mocks.NewMockCommentService(t)

			tt.setupMocks(mockCommentService)

			commentHandler := handlers.NewCommentHandler(commentServiceAdapter{mockCommentService}, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.PUT("/comments/:id", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					commentHandler.UpdateComment(c)
				})
			} else {
				router.PUT("/comments/:id", commentHandler.UpdateComment)
			}

			req, _ := http.NewRequest("PUT", "/comments/"+tt.commentID, strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

// =============================================================================
// DeleteComment Handler Tests - 表驱动测试
// =============================================================================

func TestCommentHandler_DeleteComment(t *testing.T) {
	tests := []struct {
		name           string
		commentID      string
		userID         *uint
		setupMocks     func(*mocks.MockCommentService)
		expectedStatus int
	}{
		{
			name:      "成功删除评论",
			commentID: "1",
			userID:    func() *uint { id := uint(1); return &id }(),
			setupMocks: func(cs *mocks.MockCommentService) {
				// 精确验证参数
				cs.EXPECT().DeleteComment(uint(1), uint(1)).Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			commentID:      "1",
			userID:         nil,
			setupMocks:     func(cs *mocks.MockCommentService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:      "评论不存在返回404",
			commentID: "999",
			userID:    func() *uint { id := uint(1); return &id }(),
			setupMocks: func(cs *mocks.MockCommentService) {
				cs.EXPECT().DeleteComment(uint(999), uint(1)).Return(&dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "评论不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:      "无权删除返回403",
			commentID: "1",
			userID:    func() *uint { id := uint(2); return &id }(),
			setupMocks: func(cs *mocks.MockCommentService) {
				cs.EXPECT().DeleteComment(uint(1), uint(2)).Return(&dto.ServiceError{
					Code:    dto.ErrCodeForbidden,
					Message: "无权删除此评论",
				})
			},
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommentService := mocks.NewMockCommentService(t)

			tt.setupMocks(mockCommentService)

			commentHandler := handlers.NewCommentHandler(commentServiceAdapter{mockCommentService}, nil)
			router := setupTestRouter()

			if tt.userID != nil {
				router.DELETE("/comments/:id", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					commentHandler.DeleteComment(c)
				})
			} else {
				router.DELETE("/comments/:id", commentHandler.DeleteComment)
			}

			req, _ := http.NewRequest("DELETE", "/comments/"+tt.commentID, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestCommentHandler_RequireServiceUnavailable(t *testing.T) {
	commentHandler := handlers.NewCommentHandler(nil, nil)
	router := setupTestRouter()
	router.GET("/posts/:id/comments", commentHandler.GetComments)

	req, _ := http.NewRequest("GET", "/posts/1/comments", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
