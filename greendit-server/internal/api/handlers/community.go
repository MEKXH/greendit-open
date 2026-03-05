// Package handlers 社区/子论坛相关的HTTP请求处理器
// Community处理器负责处理Community的创建、查询、更新、删除等操作
package handlers

import (
	"net/http" // HTTP常量和函数
	"time"     // 时间处理包

	appcommunity "greendit-server/internal/app/community"
	appuser "greendit-server/internal/app/user"
	appvote "greendit-server/internal/app/vote"
	domaincommunity "greendit-server/internal/domain/community"
	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin" // Gin HTTP web框架
)

// CommunityHandler 社区处理器结构体
// 负责处理所有与Community相关的HTTP请求
type CommunityHandler struct {
	service     appcommunity.Service
	userService appuser.Service
	voteService appvote.Service
}

// NewCommunityHandler 创建新的社区处理器实例
func NewCommunityHandler(service appcommunity.Service, userService appuser.Service, voteService appvote.Service) *CommunityHandler {
	return &CommunityHandler{service: service, userService: userService, voteService: voteService}
}

// requireService 检查社区服务是否可用，不可用时向客户端返回错误响应
func (h *CommunityHandler) requireService(c *gin.Context) appcommunity.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Community service unavailable"), "Community service unavailable")
		return nil
	}
	return h.service
}

// userServiceWithContext 获取用户服务实例
func (h *CommunityHandler) userServiceWithContext(c *gin.Context) appuser.Service {
	return h.userService
}

// voteServiceWithContext 获取投票服务实例
func (h *CommunityHandler) voteServiceWithContext(c *gin.Context) appvote.Service {
	return h.voteService
}

// CreateCommunity 创建新的社区/子论坛
// @Summary 创建社区
// @Description 创建一个新的社区，需要用户认证
// @Tags 社区
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreateCommunityRequest true "创建社区请求"
// @Success 201 {object} dto.APIResponse "创建成功的社区详情"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities [post]
func (h *CommunityHandler) CreateCommunity(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.CreateCommunityRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	input := domaincommunity.CreateInput{
		Name:        req.Name,
		Title:       req.Name + "社区",
		Description: req.Description,
		Rules:       req.Rules,
		Icon:        req.Icon,
		Banner:      req.Banner,
		OwnerID:     userID,
	}

	communityID, err := svc.CreateCommunity(ctx, input)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to create community")
		return
	}

	community, err := svc.GetCommunityByID(ctx, communityID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get community")
		return
	}

	var communityDTO *dto.CommunityDetailDTO
	if community != nil {
		community.IsSubscribed = true
		communityDTO = h.toCommunityDetailDTO(*community)
	}

	dto.SendResponse(c, http.StatusCreated, "Community created successfully", communityDTO)
}

// GetCommunity 根据名称获取特定社区信息
// @Summary 获取社区详情
// @Description 根据唯一名称获取特定社区的详细信息
// @Tags 社区
// @Accept json
// @Produce json
// @Param name path string true "社区名称"
// @Success 200 {object} dto.APIResponse "社区详情"
// @Failure 404 {object} dto.APIResponse "社区不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities/{name} [get]
func (h *CommunityHandler) GetCommunity(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	name := c.Param("name")

	community, err := svc.GetCommunityByName(ctx, name)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get community")
		return
	}

	if community == nil {
		dto.SendSuccessResponse(c, nil)
		return
	}

	if uid, ok := GetUserIDFromContext(c); ok {
		isSubscribed, _ := svc.IsSubscribed(ctx, uid, name)
		community.IsSubscribed = isSubscribed
	}

	// 🛡️ Security Check: Private communities require authentication and subscription
	if community.IsPrivate {
		userID, ok := GetUserIDFromContext(c)
		if !ok {
			// Unauthenticated users cannot view private communities
			dto.SendServiceErrorResponse(c, errx.NewForbiddenError("Private community requires authentication"), "Private community requires authentication")
			return
		}

		// Owner can always view
		if community.OwnerID != userID {
			// Subscribers can view (we already checked subscription above if authenticated)
			if !community.IsSubscribed {
				dto.SendServiceErrorResponse(c, errx.NewForbiddenError("You must be subscribed to view this private community"), "Access denied")
				return
			}
		}
	}

	communityDTO := h.toCommunityDetailDTO(*community)
	dto.SendSuccessResponse(c, communityDTO)
}

// GetCommunities 获取社区列表
// @Summary 获取社区列表
// @Description 分页获取社区列表，支持排序和搜索
// @Tags 社区
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param order_by query string false "排序字段"
// @Param order_direction query string false "排序方向"
// @Param search query string false "搜索关键词"
// @Success 200 {object} dto.PaginatedResponse "社区列表"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities [get]
func (h *CommunityHandler) GetCommunities(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var query dto.QueryParams
	if err := c.ShouldBindQuery(&query); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid query parameters"), "Invalid query parameters")
		return
	}
	query.Validate()

	var userID *uint
	if id, ok := GetUserIDFromContext(c); ok {
		userID = &id
	}

	communities, totalCount, err := svc.GetCommunitiesWithQuery(ctx, query.Page, query.PageSize, query.OrderBy, query.OrderDirection, query.Search, userID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get communities")
		return
	}

	if userID != nil {
		for i := range communities {
			isSubscribed, _ := svc.IsSubscribed(ctx, *userID, communities[i].Name)
			communities[i].IsSubscribed = isSubscribed
		}
	}

	communityDTOs := h.toCommunitySummaryDTOs(communities)
	dto.SendPaginatedResponse(c, communityDTOs, query.Page, query.PageSize, totalCount)
}

// GetAllCommunities 获取所有社区列表
// @Summary [管理] 获取全量社区
// @Description 管理员专用：分页获取所有社区的详细资料
// @Tags 社区管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "全量社区列表"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Router /admin/communities [get]
func (h *CommunityHandler) GetAllCommunities(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var query dto.QueryParams
	if err := c.ShouldBindQuery(&query); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid query parameters"), "Invalid query parameters")
		return
	}
	query.Validate()

	communities, totalCount, err := svc.GetAllCommunities(ctx, query.Page, query.PageSize)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get all communities")
		return
	}

	communityDTOs := h.toCommunityDetailDTOs(communities)
	dto.SendPaginatedResponse(c, communityDTOs, query.Page, query.PageSize, totalCount)
}

// UpdateCommunity 更新社区信息
// @Summary 更新社区
// @Description 更新社区资料，需要社区创建者权限
// @Tags 社区
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "社区名称"
// @Param request body dto.UpdateCommunityRequest true "更新社区请求"
// @Success 200 {object} dto.APIResponse "更新后的社区详情"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 404 {object} dto.APIResponse "社区不存在"
// @Router /communities/{name} [put]
func (h *CommunityHandler) UpdateCommunity(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	name := c.Param("name")
	community, err := svc.GetCommunityByName(ctx, name)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get community")
		return
	}

	var req dto.UpdateCommunityRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	updates := CreateUpdateMapFromEntries(
		UpdateMapEntry{"title", req.Title},
		UpdateMapEntry{"description", req.Description},
		UpdateMapEntry{"rules", req.Rules},
		UpdateMapEntry{"icon", req.Icon},
		UpdateMapEntry{"banner", req.Banner},
	)

	err = svc.UpdateCommunity(ctx, community.ID, userID, updates)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to update community")
		return
	}

	updatedCommunity, err := svc.GetCommunityByID(ctx, community.ID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get updated community")
		return
	}

	var communityDTO *dto.CommunityDetailDTO
	if updatedCommunity != nil {
		isSubscribed, _ := svc.IsSubscribed(ctx, userID, community.Name)
		updatedCommunity.IsSubscribed = isSubscribed
		communityDTO = h.toCommunityDetailDTO(*updatedCommunity)
	}
	dto.SendSuccessResponse(c, communityDTO)
}

// DeleteCommunity 删除社区
// @Summary 删除社区
// @Description 永久删除指定的社区，需要社区创建者权限
// @Tags 社区
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "社区名称"
// @Success 200 {object} dto.APIResponse "删除成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 404 {object} dto.APIResponse "社区不存在"
// @Router /communities/{name} [delete]
func (h *CommunityHandler) DeleteCommunity(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	name := c.Param("name")
	community, err := svc.GetCommunityByName(ctx, name)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get community")
		return
	}

	err = svc.DeleteCommunity(ctx, community.ID, userID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to delete community")
		return
	}

	dto.SendResponse(c, http.StatusOK, "Community deleted successfully", nil)
}

// GetCommunityPosts 获取特定社区中的所有帖子
// @Summary 获取社区帖子列表
// @Description 获取指定社区下的所有帖子，支持分页和多种排序方式
// @Tags 社区
// @Accept json
// @Produce json
// @Param name path string true "社区名称"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Param order_by query string false "排序字段"
// @Param order_direction query string false "排序方向"
// @Success 200 {object} dto.PaginatedResponse "帖子列表"
// @Failure 404 {object} dto.APIResponse "社区不存在"
// @Router /communities/{name}/posts [get]
func (h *CommunityHandler) GetCommunityPosts(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	name := c.Param("name")

	community, err := svc.GetCommunityByName(ctx, name)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get community")
		return
	}

	var query dto.QueryParams
	if err := c.ShouldBindQuery(&query); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid query parameters"), "Invalid query parameters")
		return
	}
	query.Validate()

	// Check access permissions for private communities
	if community.IsPrivate {
		userID, ok := GetUserIDFromContext(c)
		if !ok {
			dto.SendServiceErrorResponse(c, errx.NewForbiddenError("Private community requires authentication"), "Private community requires authentication")
			return
		}

		// Allow owner to view 内容
		if community.OwnerID != userID {
			isSubscribed, err := svc.IsSubscribed(ctx, userID, community.Name)
			if err != nil {
				dto.SendServiceErrorResponse(c, err, "Failed to check subscription status")
				return
			}
			if !isSubscribed {
				dto.SendServiceErrorResponse(c, errx.NewForbiddenError("You must be subscribed to view this private community"), "Access denied")
				return
			}
		}
	}

	posts, totalCount, err := svc.GetCommunityPostsWithQuery(ctx, community.ID, "", query.OrderBy, query.OrderDirection, query.Search, query.Page, query.PageSize)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get community posts")
		return
	}

	if uid, ok := GetUserIDFromContext(c); ok {
		postIDs := make([]uint, len(posts))
		for i := range posts {
			postIDs[i] = posts[i].ID
		}

		savedMap := make(map[uint]bool)
		if userSvc := h.userServiceWithContext(c); userSvc != nil {
			savedMap, _ = userSvc.BatchCheckPostsSaved(ctx, uid, postIDs)
		}

		voteMap := make(map[uint]domainvote.UserVoteStatus)
		if voteSvc := h.voteServiceWithContext(c); voteSvc != nil {
			voteMap, _ = voteSvc.BatchGetUserVotesOnPosts(ctx, uid, postIDs)
		}

		for i := range posts {
			saved := savedMap[posts[i].ID]
			voteValue := int(voteMap[posts[i].ID])
			posts[i].IsSaved = &saved
			posts[i].UserVote = &voteValue
		}
	}

	dto.SendPaginatedResponse(c, dto.ToPostListItemDTOsFromDomain(posts), query.Page, query.PageSize, totalCount)
}

// SubscribeCommunity 订阅社区
// @Summary 订阅社区
// @Description 关注并订阅指定社区，需要用户认证
// @Tags 社区订阅
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "社区名称"
// @Param request body dto.SubscribeCommunityRequest false "订阅配置"
// @Success 200 {object} dto.APIResponse "订阅成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities/{name}/subscribe [post]
func (h *CommunityHandler) SubscribeCommunity(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	name := c.Param("name")
	var req dto.SubscribeCommunityRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	notificationEnabled := true
	if req.NotificationEnabled != nil {
		notificationEnabled = *req.NotificationEnabled
	}

	err := svc.SubscribeCommunity(ctx, userID, name, notificationEnabled)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to subscribe community")
		return
	}

	dto.SendResponse(c, http.StatusOK, "Successfully subscribed to community", gin.H{"message": "成功订阅社区"})
}

// UnsubscribeCommunity 取消订阅社区
// @Summary 取消订阅
// @Description 取消对指定社区的订阅
// @Tags 社区订阅
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "社区名称"
// @Success 200 {object} dto.APIResponse "取消订阅成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "社区不存在或未订阅"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities/{name}/unsubscribe [delete]
func (h *CommunityHandler) UnsubscribeCommunity(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	name := c.Param("name")
	err := svc.UnsubscribeCommunity(ctx, userID, name)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to unsubscribe community")
		return
	}

	dto.SendResponse(c, http.StatusOK, "Successfully unsubscribed from community", gin.H{"message": "成功取消订阅社区"})
}

// CheckSubscriptionStatus 检查社区订阅状态
// @Summary 检查订阅状态
// @Description 检查当前用户是否已订阅指定社区
// @Tags 社区订阅
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "社区名称"
// @Success 200 {object} dto.APIResponse "订阅状态"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities/{name}/subscription [get]
func (h *CommunityHandler) CheckSubscriptionStatus(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	name := c.Param("name")
	isSubscribed, err := svc.IsSubscribed(ctx, userID, name)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to check subscription status")
		return
	}

	dto.SendSuccessResponse(c, dto.CommunitySubscriptionResponse{
		CommunityName: name,
		IsSubscribed:  isSubscribed,
	})
}

// GetCommunitySubscribers 获取社区订阅者列表
// @Summary 获取社区订阅者
// @Description 分页获取订阅了该社区的用户列表
// @Tags 社区订阅
// @Accept json
// @Produce json
// @Param name path string true "社区名称"
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "订阅者列表"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities/{name}/subscribers [get]
func (h *CommunityHandler) GetCommunitySubscribers(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	name := c.Param("name")

	var query dto.QueryParams
	if err := c.ShouldBindQuery(&query); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid query parameters"), "Invalid query parameters")
		return
	}
	query.Validate()

	users, totalCount, err := svc.GetSubscribersWithQuery(ctx, name, query.Page, query.PageSize, query.OrderBy, query.OrderDirection, query.Search)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get community subscribers")
		return
	}

	subscriberDTOs := h.toCommunityUserSummaryDTOs(users)
	dto.SendPaginatedResponse(c, subscriberDTOs, query.Page, query.PageSize, totalCount)
}

// UpdateSubscriptionSettings 更新订阅设置
// @Summary 更新订阅设置
// @Description 修改当前用户在该社区的订阅偏好（如通知开关）
// @Tags 社区订阅
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param name path string true "社区名称"
// @Param request body dto.UpdateSubscriptionSettingsRequest true "订阅设置请求"
// @Success 200 {object} dto.APIResponse "设置更新成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities/{name}/subscription/settings [put]
func (h *CommunityHandler) UpdateSubscriptionSettings(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	name := c.Param("name")
	var req dto.UpdateSubscriptionSettingsRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	var muteUntil *time.Time
	if req.MuteUntil != nil && *req.MuteUntil != "" {
		parsedTime, err := time.Parse(time.RFC3339, *req.MuteUntil)
		if err != nil {
			dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid mute_until format, use RFC3339"), "Invalid mute_until format, use RFC3339")
			return
		}
		muteUntil = &parsedTime
	}

	notificationEnabled := true
	if req.NotificationEnabled != nil {
		notificationEnabled = *req.NotificationEnabled
	}

	err := svc.UpdateSubscriptionSettings(ctx, userID, name, notificationEnabled, muteUntil)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to update subscription settings")
		return
	}

	dto.SendResponse(c, http.StatusOK, "Successfully updated subscription settings", gin.H{"message": "成功更新订阅设置"})
}

// GetSubscriptionStats 获取订阅统计信息
// @Summary 获取社区订阅统计
// @Description 获取指定社区的订阅者总数及活跃订阅者数
// @Tags 社区订阅
// @Accept json
// @Produce json
// @Param name path string true "社区名称"
// @Success 200 {object} dto.APIResponse "订阅统计数据"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /communities/{name}/subscription/stats [get]
func (h *CommunityHandler) GetSubscriptionStats(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	name := c.Param("name")

	stats, err := svc.GetSubscriptionStats(ctx, name)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get subscription stats")
		return
	}

	if stats == nil {
		dto.SendSuccessResponse(c, nil)
		return
	}

	response := dto.SubscriptionStatsResponse{
		TotalSubscribers:  int(stats.SubscribersCount),
		ActiveSubscribers: int(stats.ActiveSubscribers),
	}

	dto.SendSuccessResponse(c, response)
}

// toCommunitySummaryDTO 将领域社区模型转换为社区摘要DTO
func (h *CommunityHandler) toCommunitySummaryDTO(c domaincommunity.Community) dto.CommunitySummaryDTO {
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
func (h *CommunityHandler) toCommunitySummaryDTOs(communities []domaincommunity.Community) []dto.CommunitySummaryDTO {
	if len(communities) == 0 {
		return []dto.CommunitySummaryDTO{}
	}
	result := make([]dto.CommunitySummaryDTO, len(communities))
	for i, c := range communities {
		result[i] = h.toCommunitySummaryDTO(c)
	}
	return result
}

// toCommunityDetailDTO 将领域社区模型转换为社区详情DTO，包含所有者信息
func (h *CommunityHandler) toCommunityDetailDTO(c domaincommunity.Community) *dto.CommunityDetailDTO {
	result := &dto.CommunityDetailDTO{
		ID:              c.ID,
		Name:            c.Name,
		Title:           c.Title,
		Description:     c.Description,
		Icon:            c.Icon,
		Banner:          c.Banner,
		Category:        c.Category,
		Language:        c.Language,
		Rules:           c.Rules,
		Guidelines:      c.Guidelines,
		Subscribers:     c.Subscribers,
		PostCount:       c.PostCount,
		IsPrivate:       c.IsPrivate,
		IsArchived:      c.IsArchived,
		RequireApproval: c.RequireApproval,
		IsSubscribed:    c.IsSubscribed,
		OwnerID:         c.OwnerID,
		CreatedAt:       c.CreatedAt,
		UpdatedAt:       c.UpdatedAt,
	}

	if c.Owner != nil {
		result.User = &dto.UserSummaryDTO{
			ID:         c.Owner.ID,
			Username:   c.Owner.Username,
			Avatar:     c.Owner.Avatar,
			Karma:      c.Owner.Karma,
			IsVerified: c.Owner.IsVerified,
		}
	}

	return result
}

// toCommunityDetailDTOs 批量将领域社区模型转换为社区详情DTO列表
func (h *CommunityHandler) toCommunityDetailDTOs(communities []domaincommunity.Community) []dto.CommunityDetailDTO {
	if len(communities) == 0 {
		return []dto.CommunityDetailDTO{}
	}
	result := make([]dto.CommunityDetailDTO, len(communities))
	for i, c := range communities {
		detail := h.toCommunityDetailDTO(c)
		if detail != nil {
			result[i] = *detail
		}
	}
	return result
}

// toCommunityUserSummaryDTOs 将社区用户摘要列表转换为用户摘要DTO列表
func (h *CommunityHandler) toCommunityUserSummaryDTOs(users []domaincommunity.UserSummary) []dto.UserSummaryDTO {
	if len(users) == 0 {
		return []dto.UserSummaryDTO{}
	}
	result := make([]dto.UserSummaryDTO, len(users))
	for i, user := range users {
		result[i] = dto.UserSummaryDTO{
			ID:         user.ID,
			Username:   user.Username,
			Avatar:     user.Avatar,
			Karma:      user.Karma,
			IsVerified: user.IsVerified,
		}
	}
	return result
}

