// Package handlers 帖子相关的HTTP请求处理器
// Post处理器负责处理Post的创建、查询、更新、删除等操作
package handlers

import (
	"context"  // 上下文控制
	"net/http" // HTTP常量和函数
	"strconv"  // 字符串转换工具包

	apppost "greendit-server/internal/app/post"
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin" // Gin HTTP web框架
)

// PostHandler 帖子处理器结构体
// 负责处理所有与Post相关的HTTP请求
type PostHandler struct {
	service apppost.Service
}

// NewPostHandler 创建新的帖子处理器实例
// 参数：services - 服务管理器实例
// 返回：PostHandler指针
func NewPostHandler(service apppost.Service) *PostHandler {
	return &PostHandler{service: service}
}

// requireService 检查帖子服务是否可用，不可用时向客户端返回错误响应
func (h *PostHandler) requireService(c *gin.Context) apppost.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Post service unavailable"), "Post service unavailable")
		return nil
	}
	if c == nil {
		return h.service
	}
	return h.service
}

// toContentBlockInputs 将内容块请求DTO列表转换为领域层内容块输入列表
func toContentBlockInputs(blocks []dto.ContentBlockRequest) []domainpost.ContentBlockInput {
	if len(blocks) == 0 {
		return []domainpost.ContentBlockInput{}
	}
	result := make([]domainpost.ContentBlockInput, len(blocks))
	for i, block := range blocks {
		result[i] = domainpost.ContentBlockInput{
			Type:     block.Type,
			Order:    block.Order,
			Content:  block.Content,
			URL:      block.URL,
			Title:    block.Title,
			Metadata: block.Metadata,
		}
	}
	return result
}

// CreatePost 创建新帖子
// @Summary 创建帖子
// @Description 创建一个新的帖子，支持文字、链接、图片、视频、投票等类型，需要用户认证
// @Tags 帖子
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.CreatePostRequest true "创建帖子信息，包含标题、内容、社区ID、类型(可选)、URL(可选)"
// @Success 201 {object} dto.APIResponse "创建成功的帖子"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts [post]
func (h *PostHandler) CreatePost(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 从认证中间件获取当前UserID
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 绑定并验证请求数据
	var req dto.CreatePostRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	// 构建Content块
	contentBlocks := make([]domainpost.ContentBlockInput, len(req.ContentBlocks))
	for i, blockReq := range req.ContentBlocks {
		contentBlocks[i] = domainpost.ContentBlockInput{
			Type:     blockReq.Type,
			Order:    i, // 按请求数组顺序设置
			Content:  blockReq.Content,
			URL:      blockReq.URL,
			Title:    blockReq.Title,
			Metadata: blockReq.Metadata,
		}
	}

	// 构建Post输入
	input := domainpost.CreateInput{
		Title:         req.Title,
		Summary:       req.Summary,
		UserID:        userID,
		CommunityID:   req.CommunityID,
		ContentBlocks: contentBlocks,
	}

	// 调用服务层创建Post（包含Tag处理）
	postID, err := svc.CreatePostWithTags(ctx, input, req.Tags)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to create post")
		return
	}

	postDetail, err := svc.GetPostByID(ctx, postID, &userID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get created post")
		return
	}

	// 创建成功，返回201状态码和创建的Post（包含Tag）
	dto.SendResponse(c, http.StatusCreated, "Post created successfully", dto.ToPostDetailDTOFromDomain(postDetail))
}

// GetPost 获取特定帖子详情
// @Summary 获取帖子详情
// @Description 根据ID获取特定帖子的详细信息
// @Tags 帖子
// @Accept json
// @Produce json
// @Param id path int true "帖子ID"
// @Success 200 {object} dto.APIResponse "帖子详情"
// @Failure 404 {object} dto.APIResponse "帖子不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts/{id} [get]
func (h *PostHandler) GetPost(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 从URL路径参数获取PostID
	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 获取当前UserID（可选）
	var viewerID *uint
	if uid, ok := GetUserIDFromContext(c); ok {
		viewerID = &uid
	}

	// ⚡ 性能优化：
	// 先获取帖子详情，再异步增加浏览量。
	// 将写操作移出关键路径以降低读操作延迟，并在响应中乐观地递增浏览量。

	// 调用服务层获取Post详情
	postDetail, err := svc.GetPostByID(ctx, id, viewerID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get post")
		return
	}

	// 异步增加Post浏览量
	go func() {
		// 使用脱离请求的 context，确保即使客户端提前断开，异步操作也能完成。
		if err := svc.IncrementViewCount(context.WithoutCancel(ctx), id); err != nil {
			// 增加浏览量失败不应该影响Post获取，仅记录日志
			// 在实际应用中应该使用日志库记录这个错误
		}
	}()

	// 乐观更新返回给User的浏览量
	postDetail.ViewCount++

	// 成功返回Post详情
	postDTO := dto.ToPostDetailDTOFromDomain(postDetail)
	dto.SendSuccessResponse(c, postDTO)
}

// GetPosts 获取帖子列表
// @Summary 获取帖子列表
// @Description 获取所有帖子列表，支持游标分页、排序、搜索和社区筛选
// @Tags 帖子
// @Accept json
// @Produce json
// @Param community_id query int false "社区ID"
// @Param user_id query int false "用户ID"
// @Param order_by query string false "排序字段，默认为created_at (hot, new, top, active)"
// @Param cursor query string false "分页游标 (base64编码)"
// @Param page_size query int false "每页数量，默认为10"
// @Success 200 {object} dto.PaginatedListResultPostListItemDTO "帖子列表"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts [get]
func (h *PostHandler) GetPosts(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 绑定查询参数
	var query dto.QueryParams
	if err := c.ShouldBindQuery(&query); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid query parameters"), "Invalid query parameters")
		return
	}
	query.Validate() // 验证和标准化参数

	// 从查询参数获取其他筛选信息
	var communityID, userID *uint
	if cid := c.Query("community_id"); cid != "" {
		if id, err := strconv.ParseUint(cid, 10, 32); err == nil {
			communityID = new(uint)
			*communityID = uint(id)
		}
	}

	if uid := c.Query("user_id"); uid != "" {
		if id, err := strconv.ParseUint(uid, 10, 32); err == nil {
			userID = new(uint)
			*userID = uint(id)
		}
	}

	// 获取当前UserID（可选）
	var viewerID *uint
	if uid, ok := GetUserIDFromContext(c); ok {
		viewerID = &uid
	}

	// 获取上升Post标识
	isRising := c.Query("rising") == "true"

	// 设置默认排序
	if query.OrderBy == "" {
		query.OrderBy = "created_at" // 默认按创建时间排序
	}

	// 如果是上升Post请求，调整排序参数
	if isRising {
		query.OrderBy = "created_at"
		query.OrderDirection = "desc"
	}

	// 调用服务层获取Post列表
	result, err := svc.GetPosts(ctx, communityID, userID, query.OrderBy, query.PageSize, query.Cursor, viewerID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get posts")
		return
	}

	data := dto.ToPostListItemDTOsFromDomain(result.Data)

	// 成功返回带游标的Post列表
	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "success",
		"data":    data,
		"pagination": gin.H{
			"limit":       query.PageSize,
			"next_cursor": result.NextCursor,
			"has_next":    result.HasMore,
		},
	})
}

// UpdatePost 更新帖子
// @Summary 更新帖子
// @Description 更新已存在的帖子内容，需要用户认证和帖子所有权验证
// @Tags 帖子
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param request body dto.UpdatePostRequest true "更新帖子信息"
// @Success 200 {object} dto.APIResponse "更新后的帖子"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 404 {object} dto.APIResponse "帖子不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts/{id} [put]
func (h *PostHandler) UpdatePost(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 从认证中间件获取当前UserID
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 从URL路径参数获取PostID
	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 绑定并验证请求数据
	var req dto.UpdatePostRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	// 准备更新数据
	updates := CreateUpdateMapFromEntries(
		UpdateMapEntry{"title", req.Title},
		UpdateMapEntry{"summary", req.Summary},
	)

	// 如果提供了Content块，需要单独处理
	if len(req.ContentBlocks) > 0 {
		updates["content_blocks_update"] = toContentBlockInputs(req.ContentBlocks)
	}

	// 调用服务层更新Post
	err := svc.UpdatePost(ctx, id, userID, updates)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to update post")
		return
	}

	// 重新获取Post信息
	postDetail, err := svc.GetPostByID(ctx, id, &userID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get updated post")
		return
	}

	// 成功返回更新后的Post
	postDTO := dto.ToPostDetailDTOFromDomain(postDetail)
	dto.SendSuccessResponse(c, postDTO)
}

// DeletePost 删除帖子
// @Summary 删除帖子
// @Description 删除指定的帖子，需要用户认证和帖子所有权验证
// @Tags 帖子
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Success 200 {object} dto.APIResponse "删除成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 404 {object} dto.APIResponse "帖子不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts/{id} [delete]
func (h *PostHandler) DeletePost(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 从认证中间件获取当前UserID
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 从URL路径参数获取PostID
	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 调用服务层删除Post
	err := svc.DeletePost(ctx, id, userID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to delete post")
		return
	}

	// 成功返回
	dto.SendResponse(c, http.StatusOK, "Post deleted successfully", nil)
}
