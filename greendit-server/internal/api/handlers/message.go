// Package handlers 包含私信相关的HTTP请求处理器
// Message处理器负责处理Message的实时通信、历史管理等操作，类似微信、QQ的即时通讯功能
package handlers

import (
	"context"
	"errors"
	appmessage "greendit-server/internal/app/message"
	"greendit-server/internal/asyncx"
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"
	"greendit-server/internal/infra/auth"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/logger"
	ws "greendit-server/internal/infra/websocket"
	"greendit-server/internal/middleware"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// botReplyAsyncTimeout 机器人自动回复的异步任务超时时间
const botReplyAsyncTimeout = 15 * time.Second

// MessageHandler 私信处理器结构体
// 集成HTTP管理功能和WebSocket实时通信，提供完整的即时通讯体验
type MessageHandler struct {
	service    appmessage.Service     // 消息服务实例
	cache      cache.CacheService     // 缓存服务实例
	wsManager  *ws.Manager            // WebSocket管理器实例
	config     *config.Config         // 配置实例
	keyBuilder *cache.CacheKeyBuilder // Token黑名单缓存键构造器
}

// NewMessageHandler 创建新的私信处理器实例
func NewMessageHandler(service appmessage.Service, cacheService cache.CacheService, wsManager *ws.Manager, cfg *config.Config) *MessageHandler {
	return &MessageHandler{
		service:    service,
		cache:      cacheService,
		wsManager:  wsManager,
		config:     cfg,
		keyBuilder: cache.NewCacheKeyBuilder("greendit"),
	}
}

// requireService 检查消息服务是否可用，不可用时向客户端返回错误响应
func (h *MessageHandler) requireService(c *gin.Context) appmessage.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Message service unavailable"), "Message service unavailable")
		return nil
	}
	if c == nil {
		return h.service
	}
	return h.service
}

// toMinimalUserInfo 将领域最小用户信息转换为DTO
func toMinimalUserInfo(user *domainmessage.MinimalUser) dto.MinimalUserInfo {
	if user == nil {
		return dto.MinimalUserInfo{}
	}
	return dto.MinimalUserInfo{
		ID:       user.ID,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

// toMessageWithMinimalUserDTO 将领域消息（含最小用户信息）转换为DTO
func toMessageWithMinimalUserDTO(message domainmessage.MessageWithMinimalUser) dto.MessageWithMinimalUser {
	return dto.MessageWithMinimalUser{
		ID:          message.ID,
		Subject:     message.Subject,
		Content:     message.Content,
		IsRead:      message.IsRead,
		IsDelivered: message.IsDelivered,
		IsRevoked:   message.IsRevoked,
		CreatedAt:   message.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   message.UpdatedAt.Format(time.RFC3339),
		Sender:      toMinimalUserInfo(message.Sender),
		Recipient:   toMinimalUserInfo(message.Recipient),
	}
}

// toConversationWithMinimalUserDTO 将领域会话（含最小用户信息）转换为DTO
func toConversationWithMinimalUserDTO(conversation domainmessage.ConversationWithMinimalUser) dto.ConversationWithMinimalUser {
	return dto.ConversationWithMinimalUser{
		ID:                 conversation.ID,
		User1ID:            conversation.User1ID,
		User2ID:            conversation.User2ID,
		LastMessageContent: conversation.LastMessageContent,
		LastMessageTime:    conversation.LastMessageTime.Format(time.RFC3339),
		User1UnreadCount:   conversation.User1UnreadCount,
		User2UnreadCount:   conversation.User2UnreadCount,
		IsActive:           conversation.IsActive,
		CreatedAt:          conversation.CreatedAt.Format(time.RFC3339),
		UpdatedAt:          conversation.UpdatedAt.Format(time.RFC3339),
		User1:              toMinimalUserInfo(conversation.User1),
		User2:              toMinimalUserInfo(conversation.User2),
	}
}

// toMessageWithMinimalUserDTOs 批量将领域消息转换为DTO列表
func toMessageWithMinimalUserDTOs(messages []domainmessage.MessageWithMinimalUser) []dto.MessageWithMinimalUser {
	if len(messages) == 0 {
		return []dto.MessageWithMinimalUser{}
	}
	result := make([]dto.MessageWithMinimalUser, len(messages))
	for i, message := range messages {
		result[i] = toMessageWithMinimalUserDTO(message)
	}
	return result
}

// toConversationWithMinimalUserDTOs 批量将领域会话转换为DTO列表
func toConversationWithMinimalUserDTOs(conversations []domainmessage.ConversationWithMinimalUser) []dto.ConversationWithMinimalUser {
	if len(conversations) == 0 {
		return []dto.ConversationWithMinimalUser{}
	}
	result := make([]dto.ConversationWithMinimalUser, len(conversations))
	for i, conversation := range conversations {
		result[i] = toConversationWithMinimalUserDTO(conversation)
	}
	return result
}

// =============================================================================
// WebSocket 实时通信功能
// =============================================================================

// ConnectWebSocket 处理WebSocket连接升级
// @Summary WebSocket连接
// @Description 升级HTTP连接为WebSocket实时通讯连接
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 101 "协议切换成功，WebSocket连接建立"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/connect [get]
func (h *MessageHandler) ConnectWebSocket(c *gin.Context) {
	tokenString := c.GetHeader("Authorization")
	tokenFromQuery := false
	if tokenString == "" {
		tokenString = c.Query("token")
		if tokenString != "" {
			tokenFromQuery = true
		}
	}
	if tokenFromQuery {
		if !h.config.JWT.AllowWSQueryToken {
			dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("query token 已禁用，请使用 Authorization 请求头"), "query token 已禁用，请使用 Authorization 请求头")
			return
		}
		logger.Warn("WebSocket query token is deprecated; use Authorization header instead",
			zap.String("path", c.Request.URL.Path),
			zap.String("client_ip", c.ClientIP()),
		)
	}

	if tokenString == "" {
		dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("未提供认证token"), "未提供认证token")
		return
	}

	if len(tokenString) > 7 && tokenString[:7] == "Bearer " {
		tokenString = tokenString[7:]
	}

	// 黑名单校验（token已被撤销）
	if h.isTokenRevoked(c.Request.Context(), tokenString) {
		dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("token已被撤销"), "token已被撤销")
		return
	}

	claims, err := auth.ValidateToken(tokenString, []byte(h.config.JWT.Secret))
	if err != nil {
		log.Printf("JWT验证失败: %v", err)
		dto.SendServiceErrorResponse(c, errx.NewUnauthorizedError("无效的认证token"), "无效的认证token")
		return
	}

	userID := claims.UserID
	h.wsManager.HandleWebSocketWithOrigins(c, userID, h.config.CORS.AllowOrigins)
}

// isTokenRevoked 检查token是否在黑名单中
func (h *MessageHandler) isTokenRevoked(ctx context.Context, token string) bool {
	cacheSvc := h.cache
	if cacheSvc == nil {
		return false
	}

	tokenHash := auth.HashToken(token)
	cacheKey := h.keyBuilder.Build(cache.TokenBlacklistKey, tokenHash)
	return cacheSvc.Exists(ctx, cacheKey)
}

// SendRealtimeMessage 发送实时私信
// @Summary 发送实时私信
// @Description 通过WebSocket发送实时私信给指定用户，同时保存到数据库并创建会话记录
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.DirectMessageRequest true "实时私信请求"
// @Success 200 {object} dto.APIResponse "发送结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "用户不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/send [post]
func (h *MessageHandler) SendRealtimeMessage(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var req dto.DirectMessageRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	senderIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	if senderIDUint == req.ToUserID {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("不能给自己发送消息"), "不能给自己发送消息")
		return
	}

	// 使用服务层发送实时Message（会自动创建Conversation记录和WebSocketNotification）
	message, err := svc.SendRealtimeMessage(ctx,
		senderIDUint,
		req.ToUserID,
		req.Content,
		req.Subject,
	)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "发送实时消息失败")
		return
	}

	// 检查接收者是否Online
	isOnline := h.wsManager.IsUserOnline(req.ToUserID)

	// 获取Conversation信息（服务层已经创建了Conversation）
	conversation, err := svc.GetOrCreateConversation(ctx, senderIDUint, req.ToUserID)
	if err != nil {
		// 如果获取Conversation失败，记录日志但不影响Message发送
		log.Printf("获取会话信息失败: %v", err)
	}

	// 构建WebSocketMessage以供实时发送
	wsMessage := ws.WSMessage{
		Type:      ws.MessageTypeChat,
		From:      senderIDUint,
		To:        req.ToUserID,
		MessageID: message.ID,
		Content:   message.Content,
		Timestamp: h.getCurrentTimestamp(),
		Data: map[string]interface{}{
			"message_type": req.MessageType,
			"subject":      req.Subject,
			"message_id":   message.ID,
			"sender_name":  "用户", // 可以从message.Sender获取
			"is_delivered": isOnline,
		},
	}

	// 如果成功获取到Conversation信息，添加到WebSocketMessage中
	if conversation != nil {
		// 类型断言：将Data转换为map[string]interface{}
		if dataMap, ok := wsMessage.Data.(map[string]interface{}); ok {
			dataMap["conversation_id"] = conversation.ID
		} else {
			// 如果Data为nil，创建新的map
			wsMessage.Data = map[string]interface{}{
				"conversation_id": conversation.ID,
			}
		}
	}

	// 如果接收者Online，直接发送WebSocketMessage
	var sent bool
	if isOnline {
		sent = h.wsManager.SendToUser(req.ToUserID, wsMessage)
	} else {
		sent = false // 用户不在线，消息已保存到数据库，等用户上线时推送
	}

	responseData := gin.H{
		"sent":             sent,
		"recipient_online": isOnline,
		"timestamp":        wsMessage.Timestamp,
		"message_id":       message.ID,
		"message":          "消息已发送",
	}

	// 如果成功获取到Conversation信息，包含ConversationID
	if conversation != nil {
		responseData["conversation_id"] = conversation.ID
	}

	asyncParent := ctx
	if requestID := middleware.GetRequestID(c); requestID != "" {
		asyncParent = context.WithValue(asyncParent, "request_id", requestID)
	}
	conversationID := uint(0)
	if conversation != nil {
		conversationID = conversation.ID
	}
	asyncx.Launch(asyncParent, "message.bot_reply", botReplyAsyncTimeout, func(taskCtx context.Context) error {
		return svc.MaybeReplyAsBot(taskCtx, appmessage.BotReplyTrigger{
			SenderID:           senderIDUint,
			RecipientID:        req.ToUserID,
			UserContent:        req.Content,
			TriggerMessageID:   message.ID,
			TriggerMessageTime: message.CreatedAt,
			ConversationID:     conversationID,
		})
	},
		zap.Uint("sender_id", senderIDUint),
		zap.Uint("recipient_id", req.ToUserID),
		zap.Uint("trigger_message_id", message.ID),
	)

	dto.SendSuccessResponse(c, responseData)
}

// GetOnlineUsers 获取在线用户列表
// @Summary 获取在线用户列表
// @Description 获取当前所有在线用户的ID列表
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse "在线用户列表和统计信息"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/online [get]
func (h *MessageHandler) GetOnlineUsers(c *gin.Context) {
	onlineUsers := h.wsManager.GetOnlineUsers()
	onlineCount := h.wsManager.GetOnlineCount()

	dto.SendSuccessResponse(c, gin.H{
		"online_users": onlineUsers,
		"online_count": onlineCount,
		"timestamp":    h.getCurrentTimestamp(),
	})
}

// CheckUserOnlineStatus 检查指定用户在线状态
// @Summary 检查用户在线状态
// @Description 检查指定用户是否在线
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path int true "用户ID"
// @Success 200 {object} dto.APIResponse "用户在线状态信息"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/status/{user_id} [get]
func (h *MessageHandler) CheckUserOnlineStatus(c *gin.Context) {
	userIDStr := c.Param("user_id")
	userID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的用户ID"), "无效的用户ID")
		return
	}

	isOnline := h.wsManager.IsUserOnline(uint(userID))

	dto.SendSuccessResponse(c, gin.H{
		"user_id":   userID,
		"is_online": isOnline,
		"timestamp": h.getCurrentTimestamp(),
	})
}

// =============================================================================
// HTTP 消息历史管理功能 (辅助功能)
// =============================================================================

// SendMessage 发送私信（HTTP方式，用于离线消息或系统集成）
// @Summary 发送私信
// @Description 向指定用户发送私信，支持离线接收
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.SendMessageRequest true "发送私信请求"
// @Success 200 {object} dto.APIResponse "发送成功的私信"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足或用户不接收私信"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages [post]
func (h *MessageHandler) SendMessage(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	var req dto.SendMessageRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	senderIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 验证不能给自己发Message
	if senderIDUint == req.RecipientID {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("不能给自己发送消息"), "不能给自己发送消息")
		return
	}

	// 创建Message对象
	message := &domainmessage.Message{
		SenderID:    senderIDUint,
		RecipientID: req.RecipientID,
		Subject:     req.Subject,
		Content:     req.Content,
	}

	// 调用服务层创建Message
	createdMessage, err := svc.CreateMessage(ctx, message)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "发送消息失败")
		return
	}

	// 构建响应DTO,只返回必要的信息,不包含完整的User详情
	response := dto.ToSendMessageResponseFromDomain(createdMessage)

	dto.SendSuccessResponse(c, response)
}

// GetInbox 获取收件箱
// @Summary 获取收件箱
// @Description 获取用户的收件箱，支持分页返回的消息中用户信息只包含ID、用户名和头像
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码，默认为1"
// @Param limit query int false "每页数量，默认为20"
// @Success 200 {object} dto.PaginatedResponse "收件箱消息列表（含简化用户信息）"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/inbox [get]
func (h *MessageHandler) GetInbox(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 解析分页参数
	page, limit := h.parsePaginationParams(c)

	conversations, total, err := svc.GetConversations(ctx, userIDUint, page, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取会话列表失败")
		return
	}

	conversationDTOs := toConversationWithMinimalUserDTOs(conversations)
	dto.SendPaginatedResponse(c, conversationDTOs, page, limit, total)
}

// GetMessage 获取私信详情
// @Summary 获取私信详情
// @Description 获取特定私信的详细内容
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "私信ID"
// @Success 200 {object} dto.APIResponse "私信详情"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "私信不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/{id} [get]
func (h *MessageHandler) GetMessage(c *gin.Context) {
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
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的私信ID"), "无效的私信ID")
		return
	}

	message, err := svc.GetMessageByID(ctx, uint(id), userIDUint)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			dto.SendServiceErrorResponse(c, errx.NewNotFoundError("私信不存在"), "私信不存在")
		} else {
			dto.SendServiceErrorResponse(c, err, "获取私信失败")
		}
		return
	}

	dto.SendSuccessResponse(c, dto.ToMessageResponseFromDomain(message))
}

// MarkAsRead 标记私信为已读
// @Summary 标记私信为已读
// @Description 将特定私信标记为已读状态
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "私信ID"
// @Success 200 {object} dto.APIResponse "更新后的私信"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "私信不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/{id}/read [put]
func (h *MessageHandler) MarkAsRead(c *gin.Context) {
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
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的私信ID"), "无效的私信ID")
		return
	}

	if err := svc.MarkAsRead(ctx, uint(id), userIDUint); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			dto.SendServiceErrorResponse(c, errx.NewNotFoundError("私信不存在"), "私信不存在")
		} else {
			dto.SendServiceErrorResponse(c, err, "标记已读失败")
		}
		return
	}

	dto.SendResponse(c, http.StatusOK, "消息已标记为已读", nil)
}

// DeleteMessage 删除私信
// @Summary 删除私信
// @Description 删除特定私信（软删除）
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "私信ID"
// @Success 204 "删除成功"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "私信不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/{id} [delete]
func (h *MessageHandler) DeleteMessage(c *gin.Context) {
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
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的私信ID"), "无效的私信ID")
		return
	}

	if err := svc.DeleteMessage(ctx, uint(id), userIDUint); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			dto.SendServiceErrorResponse(c, errx.NewNotFoundError("私信不存在"), "私信不存在")
		} else {
			dto.SendServiceErrorResponse(c, err, "删除私信失败")
		}
		return
	}

	c.Status(http.StatusNoContent)
}

// GetConversations 获取会话列表
// @Summary 获取会话列表
// @Description 获取用户的所有会话列表，包含最后一条消息和未读数会话中的用户信息只包含ID、用户名和头像
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码，默认为1"
// @Param limit query int false "每页数量，默认为20"
// @Success 200 {object} dto.PaginatedResponse "会话列表（含简化用户信息）"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/conversations [get]
func (h *MessageHandler) GetConversations(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 解析分页参数
	page, limit := h.parsePaginationParams(c)

	conversations, total, err := svc.GetConversations(ctx, userIDUint, page, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取会话列表失败")
		return
	}

	conversationDTOs := toConversationWithMinimalUserDTOs(conversations)
	dto.SendPaginatedResponse(c, conversationDTOs, page, limit, total)
}

// GetConversation 获取对话历史
// @Summary 获取对话历史
// @Description 获取与特定用户的对话历史记录
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path int true "对话用户ID"
// @Param page query int false "页码，默认为1"
// @Param limit query int false "每页数量，默认为20"
// @Success 200 {object} dto.PaginatedResponse "对话历史"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/conversation/{user_id} [get]
func (h *MessageHandler) GetConversation(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	currentUserIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	userIDStr := c.Param("user_id")
	otherUserID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的用户ID"), "无效的用户ID")
		return
	}

	// 解析分页参数
	page, limit := h.parsePaginationParams(c)

	messages, total, err := svc.GetConversation(ctx, currentUserIDUint, uint(otherUserID), page, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取对话历史失败")
		return
	}

	messageDTOs := toMessageWithMinimalUserDTOs(messages)
	dto.SendPaginatedResponse(c, messageDTOs, page, limit, total)
}

// GetUnreadCount 获取未读私信数量
// @Summary 获取未读私信数量
// @Description 获取当前用户未读私信的数量
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse "未读私信数量"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/unread/count [get]
func (h *MessageHandler) GetUnreadCount(c *gin.Context) {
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
		dto.SendServiceErrorResponse(c, err, "获取未读数量失败")
		return
	}

	dto.SendSuccessResponse(c, gin.H{"unread_count": count})
}

// BulkMarkAsRead 批量标记为已读
// @Summary 批量标记为已读
// @Description 批量将多个私信标记为已读
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BulkMessageOperationRequest true "批量操作请求"
// @Success 200 {object} dto.APIResponse "操作结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/bulk/read [post]
func (h *MessageHandler) BulkMarkAsRead(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.BulkMessageOperationRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	if err := svc.BulkMarkAsRead(ctx, req.MessageIDs, userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "批量标记已读失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "批量标记已读成功", nil)
}

// BulkDelete 批量删除
// @Summary 批量删除
// @Description 批量删除多个私信
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BulkMessageOperationRequest true "批量操作请求"
// @Success 200 {object} dto.APIResponse "操作结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/bulk/delete [post]
func (h *MessageHandler) BulkDelete(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.BulkMessageOperationRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	if err := svc.BulkDelete(ctx, req.MessageIDs, userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "批量删除失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "批量删除成功", nil)
}

// MarkConversationAsRead 标记会话为已读
// @Summary 标记会话为已读
// @Description 标记与特定用户的会话中所有消息为已读
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path int true "对话用户ID"
// @Success 200 {object} dto.APIResponse "操作结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "会话不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/conversation/{user_id}/read [put]
func (h *MessageHandler) MarkConversationAsRead(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	otherUserIDStr := c.Param("user_id")
	otherUserID, err := strconv.ParseUint(otherUserIDStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的用户ID"), "无效的用户ID")
		return
	}

	if err := svc.MarkConversationAsRead(ctx, userIDUint, uint(otherUserID)); err != nil {
		dto.SendServiceErrorResponse(c, err, "标记会话已读失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "会话已标记为已读", nil)
}

// DeleteConversation 删除会话
// @Summary 删除会话
// @Description 删除与特定用户的会话（软删除，停用用户在会话中的活跃状态）
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user_id path int true "对话用户ID"
// @Success 204 "删除成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 404 {object} dto.APIResponse "会话不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/conversation/{user_id} [delete]
func (h *MessageHandler) DeleteConversation(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	userIDStr := c.Param("user_id")
	otherUserID, err := strconv.ParseUint(userIDStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的用户ID"), "无效的用户ID")
		return
	}

	// 获取或创建Conversation
	conversation, err := svc.GetOrCreateConversation(ctx, userIDUint, uint(otherUserID))
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取会话失败")
		return
	}

	// 删除Conversation（软删除，停用User在Conversation中的活跃状态）
	if err := svc.DeleteConversation(ctx, conversation.ID, userIDUint); err != nil {
		dto.SendServiceErrorResponse(c, err, "删除会话失败")
		return
	}

	c.Status(http.StatusNoContent)
}

// RevokeMessage 撤回消息
// @Summary 撤回消息
// @Description 撤回已发送的消息（2分钟内有效）
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "消息ID"
// @Param request body dto.RevokeMessageRequest true "撤回消息请求"
// @Success 200 {object} dto.APIResponse "撤回成功"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "权限不足"
// @Failure 404 {object} dto.APIResponse "消息不存在"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/{id}/revoke [post]
func (h *MessageHandler) RevokeMessage(c *gin.Context) {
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
	messageID, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("无效的消息ID"), "无效的消息ID")
		return
	}

	var req dto.RevokeMessageRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	err = svc.RevokeMessage(ctx, uint(messageID), userIDUint, req.Reason)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "撤回消息失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "消息撤回成功", nil)
}

// BatchRevokeMessages 批量撤回消息
// @Summary 批量撤回消息
// @Description 批量撤回多条已发送的消息（2分钟内有效）
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BatchRevokeMessageRequest true "批量撤回消息请求"
// @Success 200 {object} dto.APIResponse "批量撤回结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/batch/revoke [post]
func (h *MessageHandler) BatchRevokeMessages(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req dto.BatchRevokeMessageRequest
	if !BindJSONRequest(c, &req) {
		return
	}

	err := svc.BatchRevokeMessages(ctx, req.MessageIDs, userIDUint, req.Reason)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "批量撤回消息失败")
		return
	}

	dto.SendResponse(c, http.StatusOK, "批量撤回消息成功", nil)
}

// GetRevokedMessages 获取已撤回的消息列表
// @Summary 获取已撤回的消息列表
// @Description 获取用户已撤回的消息列表
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "页码，默认为1"
// @Param limit query int false "每页数量，默认为20"
// @Success 200 {object} dto.PaginatedResponse "已撤回消息列表"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/revoked [get]
func (h *MessageHandler) GetRevokedMessages(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	page, limit := h.parsePaginationParams(c)
	messages, total, err := svc.GetRevokedMessages(ctx, userIDUint, page, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取已撤回消息失败")
		return
	}

	dto.SendPaginatedResponse(c, dto.ToMessageResponsesFromDomain(messages), page, limit, total)
}

// SearchMessages 搜索私信
// @Summary 搜索私信
// @Description 在用户的私信中搜索关键词
// @Tags 私信
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param keyword query string true "搜索关键词"
// @Param start_date query string false "开始日期"
// @Param end_date query string false "结束日期"
// @Param page query int false "页码，默认为1"
// @Param limit query int false "每页数量，默认为20"
// @Success 200 {object} dto.PaginatedResponse "搜索结果"
// @Failure 400 {object} dto.APIResponse "请求参数错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /messages/search [get]
func (h *MessageHandler) SearchMessages(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	keyword := c.Query("keyword")
	if keyword == "" {
		dto.SendServiceErrorResponse(c, errx.NewValidationError("搜索关键词不能为空"), "搜索关键词不能为空")
		return
	}

	startDate := c.Query("start_date")
	endDate := c.Query("end_date")

	// 解析分页参数
	page, limit := h.parsePaginationParams(c)

	messages, total, err := svc.SearchMessages(ctx, userIDUint, keyword, page, limit)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "搜索私信失败")
		return
	}

	// 如果提供了日期范围，进行额外过滤
	if startDate != "" || endDate != "" {
		messages, total, err = svc.GetMessagesByDateRange(ctx, userIDUint, startDate, endDate, page, limit)
		if err != nil {
			dto.SendServiceErrorResponse(c, err, "按日期范围搜索失败")
			return
		}
	}

	// 使用统一的分页响应格式
	response := dto.NewPaginatedResponse(dto.ToMessageResponsesFromDomain(messages), page, limit, total)
	// 添加额外的搜索参数信息
	c.JSON(http.StatusOK, gin.H{
		"code":       response.Code,
		"message":    response.Message,
		"data":       response.Data,
		"pagination": response.Pagination,
		"keyword":    keyword,
		"start_date": startDate,
		"end_date":   endDate,
	})
}

// parsePaginationParams 解析分页参数
func (h *MessageHandler) parsePaginationParams(c *gin.Context) (page, limit int) {
	page = 1
	limit = 20
	if p := c.Query("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
			page = parsed
		}
	}
	if l := c.Query("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}
	return page, limit
}

// getCurrentTimestamp 获取当前时间戳
func (h *MessageHandler) getCurrentTimestamp() int64 {
	return time.Now().UnixMilli()
}
