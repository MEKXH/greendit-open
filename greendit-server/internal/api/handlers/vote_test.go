// Package handlers 投票处理器单元测试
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
	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/dto"
	"greendit-server/internal/mocks"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type voteHandlerServiceAdapter struct {
	*mocks.MockVoteService
}

func (v voteHandlerServiceAdapter) VotePost(ctx context.Context, userID, postID uint, voteType int) (*domainvote.Result, error) {
	return v.MockVoteService.VotePost(userID, postID, voteType)
}

func (v voteHandlerServiceAdapter) VoteComment(ctx context.Context, userID, commentID uint, voteType int) (*domainvote.Result, error) {
	return v.MockVoteService.VoteComment(userID, commentID, voteType)
}

func (v voteHandlerServiceAdapter) GetUserVoteOnPost(ctx context.Context, userID, postID uint) (domainvote.UserVoteStatus, error) {
	return v.MockVoteService.GetUserVoteOnPost(userID, postID)
}

func (v voteHandlerServiceAdapter) GetUserVoteOnComment(ctx context.Context, userID, commentID uint) (domainvote.UserVoteStatus, error) {
	return v.MockVoteService.GetUserVoteOnComment(userID, commentID)
}

func (v voteHandlerServiceAdapter) BatchGetUserVotesOnPosts(ctx context.Context, userID uint, postIDs []uint) (map[uint]domainvote.UserVoteStatus, error) {
	return v.MockVoteService.BatchGetUserVotesOnPosts(userID, postIDs)
}

func (v voteHandlerServiceAdapter) RemoveVote(ctx context.Context, userID uint, postID, commentID *uint) error {
	return v.MockVoteService.RemoveVote(userID, postID, commentID)
}

func (v voteHandlerServiceAdapter) Shutdown(ctx context.Context) error {
	return v.MockVoteService.Shutdown()
}

// =============================================================================
// VotePost Handler Tests - 表驱动测试
// =============================================================================

func TestVoteHandler_VotePost(t *testing.T) {
	tests := []struct {
		name           string
		postID         string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockVoteService)
		expectedStatus int
		checkResponse  func(*testing.T, map[string]interface{})
	}{
		{
			name:        "成功点赞帖子 (vote_type=1)",
			postID:      "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":1}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				response := &domainvote.Result{
					TargetID: 1,
					UserVote: domainvote.UserVoteUpvote,
					Score:    11,
					Action:   domainvote.VoteActionCreated,
				}
				// 精确验证参数：userID, postID, voteType
				vs.EXPECT().VotePost(uint(1), uint(1), 1).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, float64(1), data["user_vote"])
				assert.Equal(t, float64(11), data["score"])
			},
		},
		{
			name:        "成功踩帖子 (vote_type=-1)",
			postID:      "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":-1}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				response := &domainvote.Result{
					TargetID: 1,
					UserVote: domainvote.UserVoteDownvote,
					Score:    9,
					Action:   domainvote.VoteActionCreated,
				}
				vs.EXPECT().VotePost(uint(1), uint(1), -1).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, float64(-1), data["user_vote"])
				assert.Equal(t, float64(9), data["score"])
			},
		},
		{
			name:        "取消投票 (vote_type=0)",
			postID:      "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":0}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				response := &domainvote.Result{
					TargetID: 1,
					UserVote: domainvote.UserVoteNone,
					Score:    10,
					Action:   domainvote.VoteActionRemoved,
				}
				vs.EXPECT().VotePost(uint(1), uint(1), 0).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp map[string]interface{}) {
				data := resp["data"].(map[string]interface{})
				assert.Equal(t, float64(0), data["user_vote"])
				assert.Equal(t, float64(10), data["score"])
			},
		},
		{
			name:           "未认证返回401",
			postID:         "1",
			userID:         nil,
			requestBody:    `{"vote_type":1}`,
			setupMocks:     func(vs *mocks.MockVoteService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "帖子不存在返回404",
			postID:      "999",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":1}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				vs.EXPECT().VotePost(uint(1), uint(999), 1).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "帖子不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "无效帖子ID返回400",
			postID:         "invalid",
			userID:         func() *uint { id := uint(1); return &id }(),
			requestBody:    `{"vote_type":1}`,
			setupMocks:     func(vs *mocks.MockVoteService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVoteService := mocks.NewMockVoteService(t)

			tt.setupMocks(mockVoteService)

			voteHandler := handlers.NewVoteHandler(voteHandlerServiceAdapter{mockVoteService})
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/posts/:id/vote", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					voteHandler.VotePost(c)
				})
			} else {
				router.POST("/posts/:id/vote", voteHandler.VotePost)
			}

			req, _ := http.NewRequest("POST", "/posts/"+tt.postID+"/vote", strings.NewReader(tt.requestBody))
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
// VoteComment Handler Tests - 表驱动测试
// =============================================================================

func TestVoteHandler_VoteComment(t *testing.T) {
	tests := []struct {
		name           string
		commentID      string
		userID         *uint
		requestBody    string
		setupMocks     func(*mocks.MockVoteService)
		expectedStatus int
	}{
		{
			name:        "成功点赞评论",
			commentID:   "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":1}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				response := &domainvote.Result{
					TargetID: 1,
					UserVote: domainvote.UserVoteUpvote,
					Score:    5,
					Action:   domainvote.VoteActionCreated,
				}
				vs.EXPECT().VoteComment(uint(1), uint(1), 1).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "成功踩评论",
			commentID:   "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":-1}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				response := &domainvote.Result{
					TargetID: 1,
					UserVote: domainvote.UserVoteDownvote,
					Score:    3,
					Action:   domainvote.VoteActionCreated,
				}
				vs.EXPECT().VoteComment(uint(1), uint(1), -1).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:        "取消评论投票",
			commentID:   "1",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":0}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				response := &domainvote.Result{
					TargetID: 1,
					UserVote: domainvote.UserVoteNone,
					Score:    4,
					Action:   domainvote.VoteActionRemoved,
				}
				vs.EXPECT().VoteComment(uint(1), uint(1), 0).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:           "未认证返回401",
			commentID:      "1",
			userID:         nil,
			requestBody:    `{"vote_type":1}`,
			setupMocks:     func(vs *mocks.MockVoteService) {},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:        "评论不存在返回404",
			commentID:   "999",
			userID:      func() *uint { id := uint(1); return &id }(),
			requestBody: `{"vote_type":1}`,
			setupMocks: func(vs *mocks.MockVoteService) {
				vs.EXPECT().VoteComment(uint(1), uint(999), 1).Return(nil, &dto.ServiceError{
					Code:    dto.ErrCodeNotFound,
					Message: "评论不存在",
				})
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockVoteService := mocks.NewMockVoteService(t)

			tt.setupMocks(mockVoteService)

			voteHandler := handlers.NewVoteHandler(voteHandlerServiceAdapter{mockVoteService})
			router := setupTestRouter()

			if tt.userID != nil {
				router.POST("/comments/:id/vote", func(c *gin.Context) {
					c.Set("user_id", *tt.userID)
					voteHandler.VoteComment(c)
				})
			} else {
				router.POST("/comments/:id/vote", voteHandler.VoteComment)
			}

			req, _ := http.NewRequest("POST", "/comments/"+tt.commentID+"/vote", strings.NewReader(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
