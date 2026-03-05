package handlers_test

import (
	"greendit-server/internal/api/handlers"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/mocks"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestCommunityHandler_GetCommunityPosts_Security(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		isPrivate      bool
		userID         *uint
		isSubscribed   bool
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:          "公开社区_未登录_允许访问",
			communityName: "public_comm",
			isPrivate:     false,
			userID:        nil,
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 1, Name: "public_comm", IsPrivate: false}
				cs.EXPECT().GetCommunityByName("public_comm").Return(community, nil)
				cs.EXPECT().GetCommunityPostsWithQuery(uint(1), mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return([]domainpost.ListItem{}, int64(0), nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:          "私有社区_未登录_拒绝访问",
			communityName: "private_comm",
			isPrivate:     true,
			userID:        nil,
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 2, Name: "private_comm", IsPrivate: true}
				cs.EXPECT().GetCommunityByName("private_comm").Return(community, nil)
				// GetCommunityPostsWithQuery should NOT be called
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:          "私有社区_已登录_未订阅_拒绝访问",
			communityName: "private_comm",
			isPrivate:     true,
			userID:        func() *uint { u := uint(10); return &u }(),
			isSubscribed:  false,
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 2, Name: "private_comm", IsPrivate: true, OwnerID: 999}
				cs.EXPECT().GetCommunityByName("private_comm").Return(community, nil)
				cs.EXPECT().IsSubscribed(uint(10), "private_comm").Return(false, nil)
				// GetCommunityPostsWithQuery should NOT be called
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:          "私有社区_已登录_已订阅_允许访问",
			communityName: "private_comm",
			isPrivate:     true,
			userID:        func() *uint { u := uint(10); return &u }(),
			isSubscribed:  true,
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 2, Name: "private_comm", IsPrivate: true, OwnerID: 999}
				cs.EXPECT().GetCommunityByName("private_comm").Return(community, nil)
				cs.EXPECT().IsSubscribed(uint(10), "private_comm").Return(true, nil)

				cs.EXPECT().GetCommunityPostsWithQuery(uint(2), mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return([]domainpost.ListItem{}, int64(0), nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:          "私有社区_已登录_是所有者_允许访问",
			communityName: "private_comm",
			isPrivate:     true,
			userID:        func() *uint { u := uint(999); return &u }(), // OwnerID matches
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 2, Name: "private_comm", IsPrivate: true, OwnerID: 999}
				cs.EXPECT().GetCommunityByName("private_comm").Return(community, nil)

				cs.EXPECT().GetCommunityPostsWithQuery(uint(2), mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).
					Return([]domainpost.ListItem{}, int64(0), nil)
			},
			expectedStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockCommunityService := mocks.NewMockCommunityService(t)
			tt.setupMocks(mockCommunityService)

			// user/vote 服务传 nil，此处不测试数据填充逻辑
			communityHandler := handlers.NewCommunityHandler(communityServiceAdapter{mockCommunityService}, nil, nil)
			router := setupTestRouter()

			// 模拟可选认证
			router.GET("/communities/:name/posts", func(c *gin.Context) {
				if tt.userID != nil {
					c.Set("user_id", *tt.userID)
				}
				communityHandler.GetCommunityPosts(c)
			})

			req, _ := http.NewRequest("GET", "/communities/"+tt.communityName+"/posts", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestCommunityHandler_GetCommunity_Security(t *testing.T) {
	tests := []struct {
		name           string
		communityName  string
		isPrivate      bool
		userID         *uint
		setupMocks     func(*mocks.MockCommunityService)
		expectedStatus int
	}{
		{
			name:          "公开社区_未登录_允许访问",
			communityName: "public_comm_detail",
			isPrivate:     false,
			userID:        nil,
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 101, Name: "public_comm_detail", IsPrivate: false}
				cs.EXPECT().GetCommunityByName("public_comm_detail").Return(community, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:          "私有社区_未登录_拒绝访问",
			communityName: "private_comm_detail",
			isPrivate:     true,
			userID:        nil,
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 102, Name: "private_comm_detail", IsPrivate: true, OwnerID: 888}
				cs.EXPECT().GetCommunityByName("private_comm_detail").Return(community, nil)
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:          "私有社区_已登录_未订阅_拒绝访问",
			communityName: "private_comm_detail",
			isPrivate:     true,
			userID:        func() *uint { u := uint(10); return &u }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 102, Name: "private_comm_detail", IsPrivate: true, OwnerID: 888}
				cs.EXPECT().GetCommunityByName("private_comm_detail").Return(community, nil)
				cs.EXPECT().IsSubscribed(uint(10), "private_comm_detail").Return(false, nil)
			},
			expectedStatus: http.StatusForbidden,
		},
		{
			name:          "私有社区_已登录_已订阅_允许访问",
			communityName: "private_comm_detail",
			isPrivate:     true,
			userID:        func() *uint { u := uint(10); return &u }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 102, Name: "private_comm_detail", IsPrivate: true, OwnerID: 888}
				cs.EXPECT().GetCommunityByName("private_comm_detail").Return(community, nil)
				cs.EXPECT().IsSubscribed(uint(10), "private_comm_detail").Return(true, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:          "私有社区_已登录_是所有者_允许访问",
			communityName: "private_comm_detail",
			isPrivate:     true,
			userID:        func() *uint { u := uint(888); return &u }(),
			setupMocks: func(cs *mocks.MockCommunityService) {
				community := &domaincommunity.Community{ID: 102, Name: "private_comm_detail", IsPrivate: true, OwnerID: 888}
				cs.EXPECT().GetCommunityByName("private_comm_detail").Return(community, nil)
				cs.EXPECT().IsSubscribed(uint(888), "private_comm_detail").Return(true, nil)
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

			router.GET("/communities/:name", func(c *gin.Context) {
				if tt.userID != nil {
					c.Set("user_id", *tt.userID)
				}
				communityHandler.GetCommunity(c)
			})

			req, _ := http.NewRequest("GET", "/communities/"+tt.communityName, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}
