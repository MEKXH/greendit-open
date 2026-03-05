// Package handlers 机器人相关的HTTP请求处理器
// 机器人处理器负责AI机器人的列表查询和统计等操作
package handlers

import (
	"fmt"
	"net/http"

	appbot "greendit-server/internal/app/bot"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"
	"greendit-server/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// BotHandler Bot 相关的 HTTP 处理器
type BotHandler struct {
	service appbot.Service
	db      *gorm.DB
}

// NewBotHandler 创建 Bot Handler
func NewBotHandler(service appbot.Service, db *gorm.DB) *BotHandler {
	return &BotHandler{service: service, db: db}
}

// requireService 检查机器人服务是否可用，不可用时向客户端返回错误响应
func (h *BotHandler) requireService(c *gin.Context) appbot.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("Bot service unavailable"), "Bot service unavailable")
		return nil
	}
	return h.service
}

// ListBots 列出可用的机器人
// @Summary 获取机器人列表
// @Description 获取所有可用的AI机器人信息，包括用户名、头像、简介和AI提供商
// @Tags 机器人
// @Produce json
// @Success 200 {object} dto.APIResponse{data=[]dto.BotInfoResponse} "机器人列表"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /bots [get]
func (h *BotHandler) ListBots(c *gin.Context) {
	var bots []models.User
	if err := h.db.Where("is_bot = ?", true).Find(&bots).Error; err != nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError(fmt.Sprintf("获取机器人列表失败: %v", err)), "获取机器人列表失败")
		return
	}

	result := make([]dto.BotInfoResponse, 0, len(bots))
	for _, bot := range bots {
		result = append(result, dto.BotInfoResponse{
			ID:       bot.ID,
			Username: bot.Username,
			Avatar:   bot.Avatar,
			Bio:      bot.Bio,
			Provider: bot.BotProvider,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "success",
		"data":    result,
	})
}

// GetBotStats 获取机器人统计（admin）
// @Summary 获取机器人统计数据
// @Description 获取机器人交互统计，包括总交互次数、成功率、平均响应时间和Token消耗，需要管理员权限
// @Tags 机器人
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.APIResponse{data=dto.BotStatsResponse} "机器人统计数据"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 403 {object} dto.APIResponse "无管理员权限"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /bots/stats [get]
func (h *BotHandler) GetBotStats(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}

	botUser, err := svc.GetBotUser(c.Request.Context())
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "获取机器人用户失败")
		return
	}

	var stats struct {
		Total      int     `json:"total"`
		Success    int     `json:"success"`
		Failed     int     `json:"failed"`
		AvgTimeMs  float64 `json:"avg_time_ms"`
		TotalToken int     `json:"total_token"`
	}

	h.db.Raw(`
		SELECT
			COUNT(*) as total,
			COUNT(CASE WHEN status = 'completed' THEN 1 END) as success,
			COUNT(CASE WHEN status = 'failed' THEN 1 END) as failed,
			COALESCE(AVG(CASE WHEN status = 'completed' THEN processing_time_ms END), 0) as avg_time_ms,
			COALESCE(SUM(tokens_used), 0) as total_token
		FROM bot_interactions
		WHERE bot_user_id = ? AND deleted_at IS NULL
	`, botUser.ID).Scan(&stats)

	var successRate float64
	if stats.Total > 0 {
		successRate = float64(stats.Success) / float64(stats.Total) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "success",
		"data": dto.BotStatsResponse{
			TotalInteractions: stats.Total,
			SuccessCount:      stats.Success,
			FailedCount:       stats.Failed,
			SuccessRate:       successRate,
			AvgResponseTimeMs: int(stats.AvgTimeMs),
			TotalTokensUsed:   stats.TotalToken,
		},
	})
}
