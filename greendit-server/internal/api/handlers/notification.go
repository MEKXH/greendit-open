// Package handlers 包含通知相关的HTTP请求处理器
// Notification处理器负责处理Notification的获取、管理和设置等操作
package handlers

import (
	"net/http"
	"strconv"

	appnotification "greendit-server/internal/app/notification"
	domainnotification "greendit-server/internal/domain/notification"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin"
)

// NotificationHandler 通知处理器结构体
// 负责处理所有与Notification相关的HTTP请求
type NotificationHandler struct {
	service appnotification.Service
}

// NewNotificationHandler 创建新的通知处理器实例
func NewNotificationHandler(service appnotification.Service) *NotificationHandler {
	return &NotificationHandler{service: service}
}

// requireService 检查通知服务是否可用，不可用时向客户端返回错误响应
func (h *NotificationHandler) requireService(c *gin.Context) appnotification.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Notification service unavailable"), "Notification service unavailable")
		return nil
	}
	return h.service
}

// GetNotifications 获取用户通知列表
// @Summary 获取通知列表
// @Description 分页获取当前用户的通知列表
// @Tags 通知
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码" default(1)
// @Param limit query int false "每页数量" default(20)
// @Success 200 {object} dto.PaginatedResponse "通知列表"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Router /notifications [get]
func (h *NotificationHandler) GetNotifications(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 解析并验证查询参数
	page := 1
	limit := 20
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 && parsed <= 1000 {
			page = parsed
		} else {
			dto.SendServiceErrorResponse(c, errx.NewValidationError("页码参数无效"), "页码参数无效")
			return
		}
	}
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		} else {
			dto.SendServiceErrorResponse(c, errx.NewValidationError("每页数量参数无效"), "每页数量参数无效")
			return
		}
	}

	// 获取Notification列表
	notifications, total, err := svc.GetUserNotifications(ctx, userIDUint, page, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取通知列表失败")
		return
	}

	dto.SendPaginatedResponse(c, h.toNotificationResponses(notifications), page, limit, total)
}

// GetNotification 获取通知详情
// @Summary 获取通知详情
// @Description 获取特定通知的详细内容
// @Tags 通知
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "通知ID"
// @Success 200 {object} dto.APIResponse "通知详情"
// @Failure 404 {object} dto.APIResponse "通知不存在"
// @Router /notifications/{id} [get]
func (h *NotificationHandler) GetNotification(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的通知ID"), "无效的通知ID")
		return
	}

	notification, err := svc.GetNotificationByID(ctx, uint(id), userIDUint)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取通知详情失败")
		return
	}

	dto.SendSuccessResponse(c, h.toNotificationResponse(notification))
}

// MarkAsRead 标记通知为已读
// @Summary 标记已读
// @Description 将特定通知标记为已读状态
// @Tags 通知
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "通知ID"
// @Success 200 {object} dto.APIResponse "成功标记"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "通知不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/{id}/read [put]
func (h *NotificationHandler) MarkAsRead(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的通知ID"), "无效的通知ID")
		return
	}

	if err := svc.MarkAsRead(ctx, uint(id), userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "标记通知已读失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "通知已标记为已读", nil)
}

// MarkAllAsRead 标记所有通知为已读
// @Summary 全部标记已读
// @Description 一键将当前用户的所有未读通知标记为已读
// @Tags 通知
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse "操作成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/read-all [post]
func (h *NotificationHandler) MarkAllAsRead(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	if err := svc.MarkAllAsRead(ctx, userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "标记所有通知已读失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "所有通知已标记为已读", nil)
}

// DeleteNotification 删除通知
// @Summary 删除通知
// @Description 永久删除特定的通知记录
// @Tags 通知
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "通知ID"
// @Success 204 "删除成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "通知不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/{id} [delete]
func (h *NotificationHandler) DeleteNotification(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的通知ID"), "无效的通知ID")
		return
	}

	if err := svc.DeleteNotification(ctx, uint(id), userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "删除通知失败")
		return
	}

	c.Status(http.StatusNoContent)
}

// GetUnreadCount 获取未读通知数量
// @Summary 获取未读数
// @Description 获取当前用户未读通知的总数
// @Tags 通知
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse "未读通知数量"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/unread/count [get]
func (h *NotificationHandler) GetUnreadCount(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	count, err := svc.GetUnreadCount(ctx, userIDUint)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取未读通知数量失败")
		return
	}

	dto.SendSuccessResponse(c, gin.H{
		"unread_count": count,
	})
}

// BulkMarkAsRead 批量标记为已读
// @Summary 批量标记已读
// @Description 一键将多个指定的通知标记为已读状态
// @Tags 通知管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BulkOperationRequest true "批量操作请求"
// @Success 200 {object} dto.APIResponse "操作成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/bulk/read [post]
func (h *NotificationHandler) BulkMarkAsRead(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.BulkOperationRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	if err := svc.BulkMarkAsRead(ctx, req.NotificationIDs, userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "批量标记已读失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "批量标记已读成功", nil)
}

// BulkDelete 批量删除
// @Summary 批量删除通知
// @Description 永久删除多个指定的通知记录
// @Tags 通知管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BulkOperationRequest true "批量删除请求"
// @Success 200 {object} dto.APIResponse "操作成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/bulk/delete [post]
func (h *NotificationHandler) BulkDelete(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.BulkOperationRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	if err := svc.BulkDelete(ctx, req.NotificationIDs, userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "批量删除失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "批量删除成功", nil)
}

// BroadcastNotification 广播系统通知
// @Summary 广播系统通知
// @Description [管理专用] 向全体用户或指定用户群体广播系统通知
// @Tags 通知管理
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BroadcastNotificationRequest true "广播通知请求"
// @Success 200 {object} dto.APIResponse "广播结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/broadcast [post]
func (h *NotificationHandler) BroadcastNotification(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var req dto.BroadcastNotificationRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	if len(req.UserIDs) == 0 {
		if err := svc.BroadcastNotification(ctx, req.Title, req.Content, domainnotification.NotificationType(req.Type), req.Metadata); err != nil {
			dto.SendServiceErrorResponse(c, err, "广播通知失败")
			return
		}

		dto.SendSuccessResponse(c, gin.H{
			"message": "通知已广播给所有用户",
			"type":    "broadcast_all",
		})
		return
	}

	if err := svc.BroadcastToUsers(ctx, req.UserIDs, req.Title, req.Content, domainnotification.NotificationType(req.Type)); err != nil {
		dto.SendServiceErrorResponse(c, err, "广播通知失败")
		return
	}

	dto.SendSuccessResponse(c, gin.H{
		"message":    "通知已广播给指定用户",
		"type":       "broadcast_selected",
		"user_count": len(req.UserIDs),
	})
}

// GetNotificationSettings 获取通知设置
// @Summary 获取通知设置
// @Description 获取当前用户的通知接收偏好设置
// @Tags 通知设置
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse "通知设置详情"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/settings [get]
func (h *NotificationHandler) GetNotificationSettings(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	settings, err := svc.GetNotificationSettings(ctx, userIDUint)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取通知设置失败")
		return
	}

	dto.SendSuccessResponse(c, gin.H{
		"settings": settings,
	})
}

// UpdateNotificationSettings 更新通知设置
// @Summary 更新通知设置
// @Description 更新当前用户的通知接收偏好设置
// @Tags 通知设置
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.NotificationSettingsRequest true "更新设置请求"
// @Success 200 {object} dto.APIResponse "更新成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/settings [put]
func (h *NotificationHandler) UpdateNotificationSettings(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.NotificationSettingsRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	if err := svc.UpdateNotificationSettings(ctx, userIDUint, req.Settings); err != nil {
		dto.SendServiceErrorResponse(c, err, "更新通知设置失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "通知设置已更新", nil)
}

// GetNotificationStats 获取通知统计
// @Summary 获取通知统计
// @Description 获取用户的通知统计概览
// @Tags 通知
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.NotificationStatsResponse "统计信息"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /notifications/stats [get]
func (h *NotificationHandler) GetNotificationStats(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	stats, err := svc.GetNotificationStats(ctx, userIDUint)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取通知统计失败")
		return
	}

	statsResponse := dto.NotificationStatsResponse{
		TotalNotifications:  int(stats["total"]),
		UnreadNotifications: int(stats["unread"]),
		NotificationsByType: make(map[string]int),
	}

	dto.SendSuccessResponse(c, statsResponse)
}

// toNotificationResponse 将领域通知模型转换为通知响应DTO
func (h *NotificationHandler) toNotificationResponse(n *domainnotification.Notification) *dto.NotificationResponse {
	if n == nil {
		return nil
	}

	var readAt *string
	if n.ReadAt != nil {
		readAtStr := n.ReadAt.Format("2006-01-02T15:04:05Z07:00")
		readAt = &readAtStr
	}

	return &dto.NotificationResponse{
		ID:               n.ID,
		Title:            n.Title,
		Content:          n.Content,
		Type:             string(n.Type),
		IsRead:           n.IsRead,
		CreatedAt:        n.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		ReadAt:           readAt,
		Priority:         n.Priority,
		Metadata:         n.Metadata,
		RelatedPostID:    n.RelatedPostID,
		RelatedCommentID: n.RelatedCommentID,
	}
}

// toNotificationResponses 批量将领域通知模型转换为通知响应DTO列表
func (h *NotificationHandler) toNotificationResponses(notifications []domainnotification.Notification) []*dto.NotificationResponse {
	responses := make([]*dto.NotificationResponse, len(notifications))
	for i, notification := range notifications {
		responses[i] = h.toNotificationResponse(&notification)
	}
	return responses
}
