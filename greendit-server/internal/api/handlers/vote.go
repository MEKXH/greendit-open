// Package handlers 包含投票相关的HTTP请求处理器
// 投票处理器负责处理Post和评论的投票功能
package handlers

import (
	"greendit-server/internal/app/vote"
	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin" // Gin HTTP web框架
)

// VoteHandler 投票处理器结构体
// 负责处理所有与投票相关的HTTP请求
type VoteHandler struct {
	service vote.Service
}

// NewVoteHandler 创建新的投票处理器实例
// 参数：services - 服务管理器实例
// 返回：VoteHandler指针
func NewVoteHandler(service vote.Service) *VoteHandler {
	return &VoteHandler{service: service}
}

// toVoteResponseDTO 将领域投票结果转换为投票响应DTO
func toVoteResponseDTO(result *domainvote.Result) *dto.VoteResponseDTO {
	if result == nil {
		return nil
	}
	return &dto.VoteResponseDTO{
		TargetID:   result.TargetID,
		TargetType: result.TargetType,
		Score:      result.Score,
		Upvotes:    result.Upvotes,
		Downvotes:  result.Downvotes,
		UserVote:   result.UserVote,
		Action:     result.Action,
		Message:    result.Message,
	}
}

// VotePost 对帖子进行投票
// @Summary 对帖子投票
// @Description 对帖子进行投票，支持点赞和点踩，以及投票的切换和修改
// @Tags 投票
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "帖子ID"
// @Param request body dto.VoteRequest true "投票请求"
// @Success 200 {object} dto.APIResponse "投票操作结果消息"
// @Success 201 {object} dto.APIResponse "创建新投票成功消息"
// @Failure 400 {object} dto.APIResponse "帖子ID无效或请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "帖子不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts/{id}/vote [post]
//
// 投票逻辑说明：
// 1. 如果用户未对该帖子投票过，创建新投票
// 2. 如果用户已投票且投票类型相同，返回错误
// 3. 如果用户已投票但类型不同，则更新投票类型
// 4. VoteType0专门用于取消投票，无论之前是什么类型的投票
func (h *VoteHandler) VotePost(c *gin.Context) {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Vote service unavailable"), "Vote service unavailable")
		return
	}
	svc := h.service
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
	var req dto.VoteRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	// 调用服务层进行投票
	result, err := svc.VotePost(ctx, userID, postID, req.VoteType)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to vote post")
		return
	}

	// 确保响应不为nil
	if result == nil {
		serviceErr := errx.NewInternalError("Vote processing failed")
		dto.SendServiceErrorResponse(c, serviceErr, "Vote processing failed")
		return
	}

	// 返回详细的投票响应
	response := toVoteResponseDTO(result)
	dto.SendSuccessResponse(c, response)
}

// VoteComment 对评论进行投票
// @Summary 对评论投票
// @Description 对评论进行投票，支持点赞和点踩，以及投票的切换和修改
// @Tags 投票
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "评论ID"
// @Param request body dto.VoteRequest true "投票请求"
// @Success 200 {object} dto.APIResponse "投票操作结果消息"
// @Success 201 {object} dto.APIResponse "创建新投票成功消息"
// @Failure 400 {object} dto.APIResponse "评论ID无效或请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "评论不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /comments/{id}/vote [post]
//
// 投票逻辑说明：
// 1. 如果用户未对该评论投票过，创建新投票
// 2. 如果用户已投票且投票类型相同，返回错误
// 3. 如果用户已投票但类型不同，则更新投票类型
// 4. VoteType0专门用于取消投票，无论之前是什么类型的投票
func (h *VoteHandler) VoteComment(c *gin.Context) {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Vote service unavailable"), "Vote service unavailable")
		return
	}
	svc := h.service
	ctx := c.Request.Context()
	// 从认证中间件获取当前UserID
	userID, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 从URL路径参数获取评论ID
	commentID, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	// 绑定并验证请求数据
	var req dto.VoteRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	// 调用服务层进行投票
	result, err := svc.VoteComment(ctx, userID, commentID, req.VoteType)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to vote comment")
		return
	}

	// 确保响应不为nil
	if result == nil {
		serviceErr := errx.NewInternalError("Vote processing failed")
		dto.SendServiceErrorResponse(c, serviceErr, "Vote processing failed")
		return
	}

	// 返回详细的投票响应
	response := toVoteResponseDTO(result)
	dto.SendSuccessResponse(c, response)
}
