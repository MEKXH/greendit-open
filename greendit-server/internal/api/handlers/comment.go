// Package handlers 评论相关的HTTP请求处理器
// 评论处理器负责处理评论的创建、查询、更新、删除等操作
package handlers

import (
	appcomment "greendit-server/internal/app/comment"
	appvote "greendit-server/internal/app/vote"
	domaincomment "greendit-server/internal/domain/comment"
	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"
	"net/http" // HTTP常量和函数

	"github.com/gin-gonic/gin" // Gin HTTP web框架
)

// CommentHandler 评论处理器结构体
// 负责处理所有与评论相关的HTTP请求
type CommentHandler struct {
	service     appcomment.Service
	voteService appvote.Service
}

// NewCommentHandler 创建新的评论处理器实例
// 参数：services - 服务管理器实例
// 返回：CommentHandler指针
func NewCommentHandler(service appcomment.Service, voteService appvote.Service) *CommentHandler {
	return &CommentHandler{service: service, voteService: voteService}
}

// requireService 检查评论服务是否可用，不可用时向客户端返回错误响应
func (h *CommentHandler) requireService(c *gin.Context) appcomment.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Comment service unavailable"), "Comment service unavailable")
		return nil
	}
	if c == nil {
		return h.service
	}
	return h.service
}

// voteServiceWithContext 获取投票服务实例，用于查询评论的投票状态
func (h *CommentHandler) voteServiceWithContext(c *gin.Context) appvote.Service {
	if h.voteService == nil {
		return nil
	}
	if c == nil {
		return h.voteService
	}
	return h.voteService
}

// CreateComment 在特定帖子下创建评论
// @Summary 创建评论
// @Description 在特定帖子下创建新评论，需要用户认证
// @Tags 评论
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param request body dto.CreateCommentRequest true "创建评论信息"
// @Success 201 {object} dto.APIResponse "创建成功的评论"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts/{id}/comments [post]
func (h *CommentHandler) CreateComment(c *gin.Context) {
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
	postID, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 绑定并验证请求数据
	var req dto.CreateCommentRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	// 构建评论对象
	input := domaincomment.CreateInput{
		Content:  req.Content,
		UserID:   userID,
		PostID:   postID,
		ParentID: req.ParentID,
	}

	// 调用服务层创建评论
	commentID, err := svc.CreateComment(ctx, input)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to create comment")
		return
	}

	// 重新加载评论以获取关联的User信息
	createdComment, err := svc.GetCommentByID(ctx, commentID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get created comment")
		return
	}

	// 获取当前User对该评论的投票状态
	userVoteValue := 0
	voteSvc := h.voteServiceWithContext(c)
	if voteSvc != nil {
		status, err := voteSvc.GetUserVoteOnComment(ctx, userID, commentID)
		if err == nil {
			switch status {
			case domainvote.UserVoteUpvote:
				userVoteValue = 1
			case domainvote.UserVoteDownvote:
				userVoteValue = -1
			}
		}
	}

	// 转换为DTO
	view := *createdComment
	view.UserVote = userVoteValue
	commentDTO := dto.ToCommentDTOFromView(view)

	// 创建成功，返回201状态码和创建的评论
	dto.SendResponse(c, http.StatusCreated, "Comment created successfully", commentDTO)
}

// GetComments 获取特定帖子的所有评论
// @Summary 获取帖子评论
// @Description 获取特定帖子下的所有评论，支持分页、排序和搜索该接口为可选认证，如果用户已登录，返回的数据中将包含该用户对每条评论的投票状态
// @Tags 评论
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param page query int false "页码，默认为1"
// @Param page_size query int false "每页数量，默认为10"
// @Param order_by query string false "排序字段"
// @Param order_direction query string false "排序方向(asc/desc)，默认为desc"
// @Param search query string false "搜索关键词"
// @Success 200 {object} dto.PaginatedResponse "评论列表"
// @Failure 400 {object} dto.APIResponse "帖子ID无效"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts/{id}/comments [get]
func (h *CommentHandler) GetComments(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 从URL路径参数获取PostID
	postID, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 绑定查询参数
	var query dto.QueryParams
	if err := c.ShouldBindQuery(&query); err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("Invalid query parameters"), "Invalid query parameters")
		return
	}
	query.Validate() // 验证和标准化参数

	// 获取当前UserID（可选）
	var viewerID *uint
	if uid, ok := GetUserIDFromContext(c); ok {
		viewerID = &uid
	}

	// 调用服务层获取Post的评论列表
	comments, totalCount, err := svc.GetCommentsByPostIDWithQuery(ctx, postID, query.Page, query.PageSize, query.OrderBy, query.OrderDirection, query.Search, viewerID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get comments")
		return
	}

	// 成功返回带分页的评论列表
	commentDTOs := dto.ToCommentDTOsFromView(comments)
	dto.SendPaginatedResponse(c, commentDTOs, query.Page, query.PageSize, totalCount)
}

// UpdateComment 更新评论
// @Summary 更新评论
// @Description 更新已存在的评论内容，需要用户认证和评论所有权验证
// @Tags 评论
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "评论ID"
// @Param request body dto.UpdateCommentRequest true "更新评论信息"
// @Success 200 {object} dto.APIResponse "更新后的评论"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 404 {object} dto.APIResponse "评论不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /comments/{id} [put]
func (h *CommentHandler) UpdateComment(c *gin.Context) {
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

	// 从URL路径参数获取评论ID
	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 绑定并验证请求数据
	var req dto.UpdateCommentRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	// 调用服务层更新评论
	err := svc.UpdateComment(ctx, id, userID, req.Content)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to update comment")
		return
	}

	// 重新获取评论信息
	comment, err := svc.GetCommentByID(ctx, id)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get updated comment")
		return
	}

	userVoteValue := 0
	voteSvc := h.voteServiceWithContext(c)
	if voteSvc != nil {
		status, err := voteSvc.GetUserVoteOnComment(ctx, userID, id)
		if err == nil {
			switch status {
			case domainvote.UserVoteUpvote:
				userVoteValue = 1
			case domainvote.UserVoteDownvote:
				userVoteValue = -1
			}
		}
	}

	view := *comment
	view.UserVote = userVoteValue
	dto.SendSuccessResponse(c, dto.ToCommentDTOFromView(view))
}

// DeleteComment 删除评论
// @Summary 删除评论
// @Description 删除指定的评论，需要用户认证和评论所有权验证
// @Tags 评论
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "评论ID"
// @Success 200 {object} dto.APIResponse "删除成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 404 {object} dto.APIResponse "评论不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /comments/{id} [delete]
func (h *CommentHandler) DeleteComment(c *gin.Context) {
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

	// 从URL路径参数获取评论ID
	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 调用服务层删除评论
	err := svc.DeleteComment(ctx, id, userID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to delete comment")
		return
	}

	// 成功返回
	dto.SendResponse(c, http.StatusOK, "Comment deleted successfully", nil)
}
