// Package handlers 包含用户相关的HTTP请求处理器
// User处理器负责处理User信息查询、个人资料更新、UserContent获取、User个人设置等操作
package handlers

import (
	appcomment "greendit-server/internal/app/comment"
	appcommunity "greendit-server/internal/app/community"
	appuser "greendit-server/internal/app/user"
	domaincommunity "greendit-server/internal/domain/community"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"
	"net/http"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器结构体
type UserHandler struct {
	service          appuser.Service
	commentService   appcomment.Service
	communityService appcommunity.Service
}

// NewUserHandler 创建新的用户处理器实例
func NewUserHandler(service appuser.Service, commentService appcomment.Service, communityService appcommunity.Service) *UserHandler {
	return &UserHandler{
		service:          service,
		commentService:   commentService,
		communityService: communityService,
	}
}

// requireService 检查用户服务是否可用，不可用时向客户端返回错误响应
func (h *UserHandler) requireService(c *gin.Context) appuser.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("User service unavailable"), "User service unavailable")
		return nil
	}
	return h.service
}

// commentServiceWithContext 获取评论服务实例
func (h *UserHandler) commentServiceWithContext(c *gin.Context) appcomment.Service {
	return h.commentService
}

// communityServiceWithContext 获取社区服务实例
func (h *UserHandler) communityServiceWithContext(c *gin.Context) appcommunity.Service {
	return h.communityService
}

// GetUser 获取用户公开信息
// @Summary 获取用户资料
// @Description 根据用户名获取用户的公开资料信息
// @Tags 用户
// @Accept json
// @Produce json
// @Param username path string true "用户名"
// @Success 200 {object} dto.APIResponse "用户资料详情"
// @Failure 404 {object} dto.APIResponse "用户不存在"
// @Router /users/{username} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")

	var viewerIDPtr *uint
	if uid, ok := GetUserIDFromContext(c); ok {
		viewerIDPtr = &uid
	}

	user, err := svc.GetUserByUsername(ctx, username)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user")
		return
	}

	dto.SendSuccessResponse(c, h.toUserDTO(*user, viewerIDPtr))
}

// GetUserPosts 获取指定用户发布的所有帖子
// @Summary 获取用户帖子
// @Description 分页获取特定用户发布的帖子列表
// @Tags 用户内容
// @Accept json
// @Produce json
// @Param username path string true "用户名"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "帖子列表"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/posts [get]
func (h *UserHandler) GetUserPosts(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")

	var query dto.QueryParams
	if err := c.ShouldBindQuery(&query); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid query parameters"), "Invalid query parameters")
		return
	}
	query.Validate()

	posts, totalCount, err := svc.GetUserPostsWithQuery(ctx, username, query.Page, query.PageSize, query.OrderBy, query.OrderDirection, query.Search)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user posts")
		return
	}

	postDTOs := dto.ToPostListItemDTOsFromDomain(posts)
	dto.SendPaginatedResponse(c, postDTOs, query.Page, query.PageSize, totalCount)
}

// GetUserComments 获取指定用户发表的所有评论
// @Summary 获取用户评论
// @Description 分页获取特定用户发表的评论列表
// @Tags 用户内容
// @Accept json
// @Produce json
// @Param username path string true "用户名"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "评论列表"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/comments [get]
func (h *UserHandler) GetUserComments(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")
	pagination := GetPaginationParams(c)

	comments, totalCount, err := svc.GetUserComments(ctx, username, pagination.Page, pagination.Limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user comments")
		return
	}

	var viewerID *uint
	if uid, ok := GetUserIDFromContext(c); ok {
		viewerID = &uid
	}

	voteStatus := make(map[uint]int)
	if viewerID != nil && len(comments) > 0 {
		commentIDs := make([]uint, len(comments))
		for i, c := range comments {
			commentIDs[i] = c.ID
		}
		commentSvc := h.commentServiceWithContext(c)
		if commentSvc != nil {
			status, voteErr := commentSvc.BatchCheckCommentsVoteStatus(ctx, *viewerID, commentIDs)
			if voteErr == nil {
				voteStatus = status
			}
		}
	}

	for i := range comments {
		if vote, ok := voteStatus[comments[i].ID]; ok {
			comments[i].UserVote = vote
		}
	}

	commentDTOs := dto.ToCommentDTOsFromView(comments)
	dto.SendPaginatedResponse(c, commentDTOs, pagination.Page, pagination.Limit, totalCount)
}

// GetSavedPosts 获取指定用户收藏的帖子
// @Summary 获取收藏帖子
// @Description 获取用户收藏的帖子列表，仅限本人或隐私开放时查看
// @Tags 用户内容
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param username path string true "用户名"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "收藏帖子列表"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Router /users/{username}/saved [get]
func (h *UserHandler) GetSavedPosts(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")
	pagination := GetPaginationParams(c)

	var currentUserID uint
	if uid, ok := GetUserIDFromContext(c); ok {
		currentUserID = uid
	}

	posts, totalCount, err := svc.GetSavedPosts(ctx, username, currentUserID, pagination.Page, pagination.Limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get saved posts")
		return
	}

	postDTOs := dto.ToPostListItemDTOsFromDomain(posts)
	dto.SendPaginatedResponse(c, postDTOs, pagination.Page, pagination.Limit, totalCount)
}

// GetUserOwnedCommunities 获取用户创建的社区
// @Summary 获取拥有的社区
// @Description 获取该用户作为创建者的社区列表
// @Tags 用户内容
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param username path string true "用户名"
// @Success 200 {object} dto.APIResponse "拥有的社区列表"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/owned-comm [get]
func (h *UserHandler) GetUserOwnedCommunities(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")

	communities, err := svc.GetUserOwnedCommunities(ctx, username)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get owned communities")
		return
	}

	communityDTOs := h.toCommunitySummaryDTOs(communities)
	dto.SendSuccessResponse(c, communityDTOs)
}

// GetUserSubscriptions 获取用户订阅的社区
// @Summary 获取订阅的社区
// @Description 获取该用户关注并订阅的社区列表
// @Tags 用户内容
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param username path string true "用户名"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "订阅的社区列表"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "用户不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/subscriptions [get]
func (h *UserHandler) GetUserSubscriptions(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	_, ok := RequireAuth(c)
	if !ok {
		return
	}

	username := c.Param("username")
	user, err := svc.GetUserByUsername(ctx, username)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user")
		return
	}

	pagination := GetPaginationParams(c)
	communitySvc := h.communityServiceWithContext(c)
	if communitySvc == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Community service unavailable"), "Community service unavailable")
		return
	}
	communities, totalCount, err := communitySvc.GetUserSubscriptions(ctx, user.ID, pagination.Page, pagination.Limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user subscriptions")
		return
	}

	for i := range communities {
		communities[i].IsSubscribed = true
	}
	communityDTOs := h.toCommunitySummaryDTOs(communities)
	dto.SendPaginatedResponse(c, communityDTOs, pagination.Page, pagination.Limit, totalCount)
}

// UpdateProfile 更新用户个人资料
// @Summary 更新个人资料
// @Description 更新当前登录用户的个人资料字段
// @Tags 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdateProfileRequest true "更新个人资料请求"
// @Success 200 {object} dto.APIResponse "更新后的用户资料"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.UpdateProfileRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	updates := CreateUpdateMapFromEntries(
		UpdateMapEntry{"avatar", req.Avatar},
		UpdateMapEntry{"bio", req.Bio},
		UpdateMapEntry{"age", req.Age},
		UpdateMapEntry{"gender", req.Gender},
		UpdateMapEntry{"address", req.Address},
		UpdateMapEntry{"birthday", req.Birthday},
		UpdateMapEntry{"website", req.Website},
		UpdateMapEntry{"occupation", req.Occupation},
		UpdateMapEntry{"interests", req.Interests},
	)

	user, err := svc.UpdateProfile(ctx, userID, updates)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to update profile")
		return
	}

	dto.SendSuccessResponse(c, h.toUserDTO(*user, &userID))
}

// UpdatePrivacySettings 更新用户隐私设置
// @Summary 更新隐私设置
// @Description 更新当前登录用户的隐私配置
// @Tags 用户
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.UpdatePrivacySettingsRequest true "更新隐私设置请求"
// @Success 200 {object} dto.APIResponse "更新后的用户资料"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/privacy [put]
func (h *UserHandler) UpdatePrivacySettings(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.UpdatePrivacySettingsRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	update := domainuser.PrivacySettingsUpdate{
		IsProfilePublic:      req.IsProfilePublic,
		ShowBio:              req.ShowBio,
		ShowOnlineStatus:     req.ShowOnlineStatus,
		ShowEmail:            req.ShowEmail,
		ShowCreatedAt:        req.ShowCreatedAt,
		ShowAge:              req.ShowAge,
		ShowGender:           req.ShowGender,
		ShowAddress:          req.ShowAddress,
		ShowBirthday:         req.ShowBirthday,
		ShowWebsite:          req.ShowWebsite,
		ShowOccupation:       req.ShowOccupation,
		ShowInterests:        req.ShowInterests,
		IsPostsPublic:        req.IsPostsPublic,
		IsCommentsPublic:     req.IsCommentsPublic,
		IsSavedPostsPublic:   req.IsSavedPostsPublic,
		IsVoteHistoryPublic:  req.IsVoteHistoryPublic,
		AllowPrivateMessages: req.AllowPrivateMessages,
	}

	updatedUser, err := svc.UpdatePrivacySettings(ctx, userID, &update)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to update privacy settings")
		return
	}

	dto.SendSuccessResponse(c, h.toUserDTO(*updatedUser, &userID))
}

// SavePost 收藏帖子
// @Summary 收藏帖子
// @Description 将指定的帖子添加到当前用户的收藏夹
// @Tags 用户交互
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} dto.APIResponse "收藏成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "帖子不存在"
// @Router /users/posts/{id}/save [post]
func (h *UserHandler) SavePost(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	postID, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	if err := svc.SavePost(ctx, userID, postID); err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to save post")
		return
	}

	dto.SendSuccessResponse(c, dto.PostSavedResponse{
		PostID:  postID,
		IsSaved: true,
	})
}

// UnsavePost 取消收藏帖子
// @Summary 取消收藏
// @Description 从当前用户的收藏夹中移除指定的帖子
// @Tags 用户交互
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} dto.APIResponse "取消收藏成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "帖子不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/posts/{id}/unsave [delete]
func (h *UserHandler) UnsavePost(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	postID, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	if err := svc.UnsavePost(ctx, userID, postID); err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to unsave post")
		return
	}

	dto.SendSuccessResponse(c, dto.PostSavedResponse{
		PostID:  postID,
		IsSaved: false,
	})
}

// CheckPostSaved 检查帖子是否已被收藏
// @Summary 检查收藏状态
// @Description 检查当前用户是否已收藏指定的帖子
// @Tags 用户交互
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} dto.APIResponse "收藏状态"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "帖子不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/posts/{id}/saved [get]
func (h *UserHandler) CheckPostSaved(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	postID, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	isSaved, err := svc.IsPostSaved(ctx, userID, postID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to check post saved status")
		return
	}

	dto.SendSuccessResponse(c, dto.PostSavedResponse{
		PostID:  postID,
		IsSaved: isSaved,
	})
}

// FollowUser 关注用户
// @Summary 关注用户
// @Description 关注指定用户，需要认证
// @Tags 用户交互
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param username path string true "被关注者用户名"
// @Success 200 {object} dto.APIResponse "关注成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "用户不存在"
// @Router /users/{username}/follow [post]
func (h *UserHandler) FollowUser(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	followerID, ok := RequireAuth(c)
	if !ok {
		return
	}

	username := c.Param("username")
	followingUser, err := svc.GetUserByUsername(ctx, username)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user")
		return
	}

	if err := svc.FollowUser(ctx, followerID, followingUser.ID); err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to follow user")
		return
	}

	dto.SendResponse(c, http.StatusOK, "关注成功", nil)
}

// UnfollowUser 取消关注用户
// @Summary 取消关注
// @Description 取消对指定用户的关注
// @Tags 用户交互
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param username path string true "用户名"
// @Success 200 {object} dto.APIResponse "取消关注成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "用户不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/unfollow [post]
func (h *UserHandler) UnfollowUser(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	followerID, ok := RequireAuth(c)
	if !ok {
		return
	}

	username := c.Param("username")
	followingUser, err := svc.GetUserByUsername(ctx, username)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user")
		return
	}

	if err := svc.UnfollowUser(ctx, followerID, followingUser.ID); err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to unfollow user")
		return
	}

	dto.SendResponse(c, http.StatusOK, "取消关注成功", nil)
}

// CheckFollowStatus 检查是否关注用户
// @Summary 检查关注状态
// @Description 检查当前用户是否已关注指定用户
// @Tags 用户交互
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param username path string true "用户名"
// @Success 200 {object} dto.APIResponse "关注状态"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "用户不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/follow [get]
func (h *UserHandler) CheckFollowStatus(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	followerID, ok := RequireAuth(c)
	if !ok {
		return
	}

	username := c.Param("username")
	followingUser, err := svc.GetUserByUsername(ctx, username)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user")
		return
	}

	isFollowing, err := svc.IsFollowing(ctx, followerID, followingUser.ID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to check follow status")
		return
	}

	dto.SendSuccessResponse(c, gin.H{
		"is_following": isFollowing,
		"username":     username,
	})
}

// GetFollowers 获取用户的粉丝列表
// @Summary 获取粉丝列表
// @Description 获取指定用户的粉丝列表（分页）
// @Tags 用户交互
// @Accept json
// @Produce json
// @Param username path string true "用户名"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "粉丝列表"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/followers [get]
func (h *UserHandler) GetFollowers(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")
	pagination := GetPaginationParams(c)

	followers, totalCount, err := svc.GetFollowers(ctx, username, pagination.Page, pagination.Limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get followers")
		return
	}

	followerDTOs := h.toUserSummaryDTOs(followers)
	dto.SendPaginatedResponse(c, followerDTOs, pagination.Page, pagination.Limit, totalCount)
}

// GetFollowing 获取用户的关注列表
// @Summary 获取关注列表
// @Description 获取指定用户关注的人员列表（分页）
// @Tags 用户交互
// @Accept json
// @Produce json
// @Param username path string true "用户名"
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "关注列表"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/following [get]
func (h *UserHandler) GetFollowing(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")
	pagination := GetPaginationParams(c)

	following, totalCount, err := svc.GetFollowing(ctx, username, pagination.Page, pagination.Limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get following")
		return
	}

	followingDTOs := h.toUserSummaryDTOs(following)
	dto.SendPaginatedResponse(c, followingDTOs, pagination.Page, pagination.Limit, totalCount)
}

// GetFollowStats 获取用户的关注统计信息
// @Summary 获取关注统计
// @Description 获取指定用户的关注数和粉丝数
// @Tags 用户交互
// @Accept json
// @Produce json
// @Param username path string true "用户名"
// @Success 200 {object} dto.APIResponse "关注统计"
// @Failure 404 {object} dto.APIResponse "用户不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /users/{username}/follow-stats [get]
func (h *UserHandler) GetFollowStats(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	username := c.Param("username")

	user, err := svc.GetUserByUsername(ctx, username)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get user")
		return
	}

	stats, err := svc.GetFollowStats(ctx, user.ID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get follow stats")
		return
	}

	dto.SendSuccessResponse(c, dto.FollowStatsResponse{FollowersCount: stats.FollowersCount, FollowingCount: stats.FollowingCount})
}

// toUserDTO 将领域用户模型转换为用户DTO，根据隐私设置和查看者身份过滤敏感字段
func (h *UserHandler) toUserDTO(user domainuser.Profile, viewerID *uint) dto.UserDTO {
	isOwner := viewerID != nil && *viewerID == user.ID

	userDTO := dto.UserDTO{
		ID:             user.ID,
		Username:       user.Username,
		Avatar:         user.Avatar,
		Karma:          user.Karma,
		FollowersCount: user.FollowersCount,
		FollowingCount: user.FollowingCount,
	}

	if isOwner || user.PrivacySettings.ShowEmail {
		userDTO.Email = user.Email
	}
	if isOwner || user.PrivacySettings.ShowBio {
		userDTO.Bio = user.Bio
	}
	if isOwner || user.PrivacySettings.ShowOnlineStatus {
		userDTO.OnlineStatus = user.OnlineStatus
	}
	if isOwner || user.PrivacySettings.ShowCreatedAt {
		createdAt := user.CreatedAt
		userDTO.CreatedAt = &createdAt
	}

	if isOwner || user.PrivacySettings.ShowAge {
		userDTO.Age = user.Age
	}
	if isOwner || user.PrivacySettings.ShowGender {
		userDTO.Gender = user.Gender
	}
	if isOwner || user.PrivacySettings.ShowAddress {
		userDTO.Address = user.Address
	}
	if isOwner || user.PrivacySettings.ShowBirthday {
		userDTO.Birthday = user.Birthday
	}
	if isOwner || user.PrivacySettings.ShowWebsite {
		userDTO.Website = user.Website
	}
	if isOwner || user.PrivacySettings.ShowOccupation {
		userDTO.Occupation = user.Occupation
	}
	if isOwner || user.PrivacySettings.ShowInterests {
		userDTO.Interests = user.Interests
	}

	if isOwner {
		privacy := user.PrivacySettings
		userDTO.PrivacySettings = &privacy
	}

	return userDTO
}

// toUserSummaryDTO 将领域用户摘要转换为用户摘要DTO
func (h *UserHandler) toUserSummaryDTO(u domainuser.Summary) dto.UserSummaryDTO {
	return dto.UserSummaryDTO{
		ID:         u.ID,
		Username:   u.Username,
		Avatar:     u.Avatar,
		Karma:      u.Karma,
		IsVerified: u.IsVerified,
	}
}

// toUserSummaryDTOs 批量将领域用户摘要转换为用户摘要DTO列表
func (h *UserHandler) toUserSummaryDTOs(users []domainuser.Summary) []dto.UserSummaryDTO {
	if len(users) == 0 {
		return []dto.UserSummaryDTO{}
	}
	result := make([]dto.UserSummaryDTO, len(users))
	for i, u := range users {
		result[i] = h.toUserSummaryDTO(u)
	}
	return result
}

// toCommunitySummaryDTO 将领域社区模型转换为社区摘要DTO
func (h *UserHandler) toCommunitySummaryDTO(c domaincommunity.Community) dto.CommunitySummaryDTO {
	isSubscribed := c.IsSubscribed
	return dto.CommunitySummaryDTO{
		ID:           c.ID,
		Name:         c.Name,
		Title:        c.Title,
		Description:  c.Description,
		Icon:         c.Icon,
		Subscribers:  c.Subscribers,
		IsPrivate:    c.IsPrivate,
		IsSubscribed: &isSubscribed,
	}
}

// toCommunitySummaryDTOs 批量将领域社区模型转换为社区摘要DTO列表
func (h *UserHandler) toCommunitySummaryDTOs(communities []domaincommunity.Community) []dto.CommunitySummaryDTO {
	if len(communities) == 0 {
		return []dto.CommunitySummaryDTO{}
	}
	result := make([]dto.CommunitySummaryDTO, len(communities))
	for i, c := range communities {
		result[i] = h.toCommunitySummaryDTO(c)
	}
	return result
}
