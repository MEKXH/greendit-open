// Package handlers 健康检查处理器
// 提供详细的系统健康状态检查
package handlers

import (
	"context"
	"net/http"
	"time"

	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/queue"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// HealthHandler 健康检查处理器
type HealthHandler struct {
	db           *gorm.DB
	cacheService cache.CacheService
	queueService queue.QueueService
	version      string
}

// NewHealthHandler 创建健康检查处理器实例
// 参数:
//   - db: 数据库连接
//   - cacheService: 缓存服务（可为nil）
//   - queueService: 队列服务（可为nil）
//   - version: 应用版本号（通过 ldflags 注入）
func NewHealthHandler(db *gorm.DB, cacheService cache.CacheService, queueService queue.QueueService, version string) *HealthHandler {
	if version == "" {
		version = "dev"
	}
	return &HealthHandler{
		db:           db,
		cacheService: cacheService,
		queueService: queueService,
		version:      version,
	}
}

// ServiceStatus 单个服务的健康状态
type ServiceStatus struct {
	Status  string `json:"status"`            // "healthy", "unhealthy", "disabled"
	Latency string `json:"latency,omitempty"` // 响应延迟
	Error   string `json:"error,omitempty"`   // 错误信息（如果有）
}

// HealthResponse 健康检查响应结构
type HealthResponse struct {
	Status    string                   `json:"status"`    // 整体状态: "healthy", "degraded", "unhealthy"
	Timestamp time.Time                `json:"timestamp"` // 检查时间
	Version   string                   `json:"version"`   // 应用版本
	Uptime    string                   `json:"uptime"`    // 运行时间
	Services  map[string]ServiceStatus `json:"services"`  // 各服务状态
}

// 应用启动时间，用于计算uptime
var startTime = time.Now()

// HealthCheck 执行详细的健康检查
// @Summary 详细健康检查
// @Description 检查所有依赖服务的健康状态，包括数据库、Redis、RabbitMQ等
// @Tags 系统
// @Produce json
// @Success 200 {object} HealthResponse "所有服务正常"
// @Success 503 {object} HealthResponse "部分或全部服务异常"
// @Failure 500 {object} map[string]string "服务器内部错误"
// @Router /health [get]
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	response := HealthResponse{
		Timestamp: time.Now(),
		Version:   h.version,
		Uptime:    time.Since(startTime).Round(time.Second).String(),
		Services:  make(map[string]ServiceStatus),
	}

	overallHealthy := true
	hasDegraded := false

	// 检查 PostgreSQL
	dbStatus := h.checkDatabase(ctx)
	response.Services["postgresql"] = dbStatus
	if dbStatus.Status != "healthy" {
		overallHealthy = false
	}

	// 检查 Redis
	redisStatus := h.checkRedis(ctx)
	response.Services["redis"] = redisStatus
	if redisStatus.Status == "unhealthy" {
		hasDegraded = true
	}

	// 检查 RabbitMQ
	rabbitStatus := h.checkRabbitMQ()
	response.Services["rabbitmq"] = rabbitStatus
	if rabbitStatus.Status == "unhealthy" {
		hasDegraded = true
	}

	// 设置整体状态
	if !overallHealthy {
		response.Status = "unhealthy"
		c.JSON(http.StatusServiceUnavailable, response)
		return
	} else if hasDegraded {
		response.Status = "degraded"
		c.JSON(http.StatusOK, response)
		return
	}

	response.Status = "healthy"
	c.JSON(http.StatusOK, response)
}

// checkDatabase 检查数据库连接状态
func (h *HealthHandler) checkDatabase(ctx context.Context) ServiceStatus {
	start := time.Now()

	sqlDB, err := h.db.DB()
	if err != nil {
		return ServiceStatus{
			Status: "unhealthy",
			Error:  "无法获取数据库连接: " + err.Error(),
		}
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		return ServiceStatus{
			Status: "unhealthy",
			Error:  "数据库连接失败: " + err.Error(),
		}
	}

	return ServiceStatus{
		Status:  "healthy",
		Latency: time.Since(start).Round(time.Millisecond).String(),
	}
}

// checkRedis 检查Redis连接状态
func (h *HealthHandler) checkRedis(ctx context.Context) ServiceStatus {
	if h.cacheService == nil {
		return ServiceStatus{
			Status: "disabled",
		}
	}

	start := time.Now()
	if err := h.cacheService.Ping(ctx); err != nil {
		return ServiceStatus{
			Status: "unhealthy",
			Error:  "Redis连接失败: " + err.Error(),
		}
	}

	return ServiceStatus{
		Status:  "healthy",
		Latency: time.Since(start).Round(time.Millisecond).String(),
	}
}

// checkRabbitMQ 检查RabbitMQ连接状态
func (h *HealthHandler) checkRabbitMQ() ServiceStatus {
	if h.queueService == nil {
		return ServiceStatus{
			Status: "disabled",
		}
	}

	if !h.queueService.IsConnected() {
		return ServiceStatus{
			Status: "unhealthy",
			Error:  "RabbitMQ未连接",
		}
	}

	return ServiceStatus{
		Status: "healthy",
	}
}

// SimpleLivenessCheck 简单存活检查（用于k8s liveness probe）
// @Summary 存活检查
// @Description 快速检查服务是否存活
// @Tags 系统
// @Produce json
// @Success 200 {object} map[string]string "服务存活"
// @Failure 500 {object} map[string]string "服务器内部错误"
// @Router /livez [get]
func (h *HealthHandler) SimpleLivenessCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "alive",
	})
}

// SimpleReadinessCheck 简单就绪检查（用于k8s readiness probe）
// @Summary 就绪检查
// @Description 检查服务是否已准备好接收流量
// @Tags 系统
// @Produce json
// @Success 200 {object} map[string]string "服务就绪"
// @Success 503 {object} map[string]string "服务未就绪"
// @Failure 500 {object} map[string]string "服务器内部错误"
// @Router /readyz [get]
func (h *HealthHandler) SimpleReadinessCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	// 只检查核心依赖（数据库）
	sqlDB, err := h.db.DB()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"error":  "database unavailable",
		})
		return
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "not ready",
			"error":  "database connection failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "ready",
	})
}
