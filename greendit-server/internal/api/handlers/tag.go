// Package handlers 标签相关的HTTP请求处理器
package handlers

import (
	"net/http"
	"strconv"

	apptag "greendit-server/internal/app/tag"
	domaintag "greendit-server/internal/domain/tag"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin"
)

// TagHandler 标签处理器结构体
type TagHandler struct {
	service apptag.Service
}

// NewTagHandler 创建新的标签处理器实例
func NewTagHandler(service apptag.Service) *TagHandler {
	return &TagHandler{service: service}
}

// requireService 检查标签服务是否可用，不可用时向客户端返回错误响应
func (h *TagHandler) requireService(c *gin.Context) apptag.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Tag service unavailable"), "Tag service unavailable")
		return nil
	}
	return h.service
}

// GetPopularTags 获取热门标签
// @Summary 获取热门标签
// @Description 获取按使用频次排序的热门标签列表
// @Tags 标签
// @Accept json
// @Produce json
// @Param limit query int false "返回数量，默认20，最大100"
// @Success 200 {object} dto.APIResponse "热门标签列表"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /tags/popular [get]
func (h *TagHandler) GetPopularTags(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	tags, err := svc.GetPopularTags(ctx, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get popular tags")
		return
	}

	dto.SendSuccessResponse(c, map[string]interface{}{
		"tags":  h.toTagDTOs(tags),
		"count": len(tags),
	})
}

// SearchTags 搜索标签
// @Summary 搜索标签
// @Description 根据关键词搜索标签，支持分页
// @Tags 标签
// @Accept json
// @Produce json
// @Param q query string true "搜索关键词"
// @Param page query int false "页码，默认1"
// @Param limit query int false "每页数量，默认20，最大100"
// @Success 200 {object} dto.PaginatedResponse "标签搜索结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /tags/search [get]
func (h *TagHandler) SearchTags(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	query := c.Query("q")
	if query == "" {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("搜索关键词不能为空"), "搜索关键词不能为空")
		return
	}

	pageStr := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	tags, total, err := svc.SearchTags(ctx, query, page, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to search tags")
		return
	}

	dto.SendPaginatedResponse(c, map[string]interface{}{
		"tags": h.toTagDTOs(tags),
	}, page, limit, total)
}

// GetTagByID 根据ID获取标签详情
// @Summary 获取标签详情
// @Description 根据标签ID获取标签详情
// @Tags 标签
// @Accept json
// @Produce json
// @Param id path int true "标签ID"
// @Success 200 {object} dto.APIResponse "标签详情"
// @Failure 400 {object} dto.APIResponse "无效的标签ID"
// @Failure 404 {object} dto.APIResponse "标签不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /tags/{id} [get]
func (h *TagHandler) GetTagByID(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	tag, err := svc.GetTagByID(ctx, id)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get tag")
		return
	}

	dto.SendSuccessResponse(c, h.toTagDTO(*tag))
}

// GetTagsByPostID 获取帖子的标签
// @Summary 获取帖子标签
// @Description 获取指定帖子关联的所有标签
// @Tags 标签
// @Accept json
// @Produce json
// @Param id path int true "帖子ID"
// @Success 200 {object} dto.APIResponse "标签列表"
// @Failure 400 {object} dto.APIResponse "无效的帖子ID"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /posts/{id}/tags [get]
func (h *TagHandler) GetTagsByPostID(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	postID, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	tags, err := svc.GetTagsByPostID(ctx, postID)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get post tags")
		return
	}

	dto.SendSuccessResponse(c, map[string]interface{}{
		"tags":  h.toTagDTOs(tags),
		"count": len(tags),
	})
}

// CreateTag 创建新标签
// @Summary 创建标签
// @Description 创建一个新的标签，需要用户认证
// @Tags 标签
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body object true "创建标签请求"
// @Success 201 {object} dto.APIResponse "标签创建成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /tags [post]
func (h *TagHandler) CreateTag(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	_, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req struct {
		Name        string `json:"name" binding:"required,min=1,max=50"`
		Color       string `json:"color,omitempty" binding:"max=7"`
		Description string `json:"description,omitempty" binding:"max=500"`
	}

	if !BindJSONRequest(c, &req) {
		return
	}

	tag, err := svc.CreateTag(ctx, req.Name, req.Color, req.Description)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to create tag")
		return
	}

	c.JSON(http.StatusCreated, dto.APIResponse{
		Code:    http.StatusCreated,
		Message: "标签创建成功",
		Data:    h.toTagDTO(*tag),
	})
}

// UpdateTag 更新标签
// @Summary 更新标签
// @Description 更新指定标签的可编辑信息，需要用户认证
// @Tags 标签
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "标签ID"
// @Param request body object true "更新标签请求"
// @Success 200 {object} dto.APIResponse "标签更新成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "标签不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /tags/{id} [put]
func (h *TagHandler) UpdateTag(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	_, ok := RequireAuth(c)
	if !ok {
		return
	}

	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	var req struct {
		Color       string `json:"color,omitempty" binding:"max=7"`
		Description string `json:"description,omitempty" binding:"max=500"`
	}

	if !BindJSONRequest(c, &req) {
		return
	}

	updates := make(map[string]interface{})
	if req.Color != "" {
		updates["color"] = req.Color
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}

	err := svc.UpdateTag(ctx, id, updates)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to update tag")
		return
	}

	tag, err := svc.GetTagByID(ctx, id)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to get updated tag")
		return
	}

	dto.SendSuccessResponse(c, h.toTagDTO(*tag))
}

// DeleteTag 删除标签
// @Summary 删除标签
// @Description 删除指定标签，需要用户认证
// @Tags 标签
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "标签ID"
// @Success 200 {object} dto.APIResponse "标签删除成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "标签不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /tags/{id} [delete]
func (h *TagHandler) DeleteTag(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	_, ok := RequireAuth(c)
	if !ok {
		return
	}

	id, ok := ValidateIDParam(c, "id")
	if !ok {
		return
	}

	err := svc.DeleteTag(ctx, id)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "Failed to delete tag")
		return
	}

	dto.SendResponse(c, http.StatusOK, "标签删除成功", nil)
}

// toTagDTO 将领域标签模型转换为标签DTO
func (h *TagHandler) toTagDTO(tag domaintag.Tag) dto.TagDTO {
	return dto.TagDTO{
		ID:          tag.ID,
		Name:        tag.Name,
		Color:       tag.Color,
		Description: tag.Description,
		UsageCount:  tag.UsageCount,
	}
}

// toTagDTOs 批量将领域标签模型转换为标签DTO列表
func (h *TagHandler) toTagDTOs(tags []*domaintag.Tag) []dto.TagDTO {
	if len(tags) == 0 {
		return []dto.TagDTO{}
	}
	result := make([]dto.TagDTO, len(tags))
	for i, tag := range tags {
		if tag != nil {
			result[i] = h.toTagDTO(*tag)
		}
	}
	return result
}
