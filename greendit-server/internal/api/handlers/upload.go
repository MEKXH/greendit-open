// Package handlers 包含文件上传相关的HTTP请求处理器
package handlers

import (
	"fmt"
	"mime/multipart"

	appupload "greendit-server/internal/app/upload"
	domainupload "greendit-server/internal/domain/upload"
	"greendit-server/internal/dto"
	"greendit-server/internal/errx"

	"github.com/gin-gonic/gin"
)

// UploadHandler 上传处理器
type UploadHandler struct {
	service appupload.Service
}

// NewUploadHandler 创建上传处理器
func NewUploadHandler(service appupload.Service) *UploadHandler {
	return &UploadHandler{service: service}
}

// requireService 检查上传服务是否可用，不可用时向客户端返回错误响应
func (h *UploadHandler) requireService(c *gin.Context) appupload.Service {
	if h.service == nil {
		dto.SendServiceErrorResponse(c, errx.NewInternalError("上传服务不可用"), "上传服务不可用")
		return nil
	}
	if c == nil {
		return h.service
	}
	return h.service
}

// UploadImage @Summary 上传图片
// @Description 上传图片文件到腾讯云COS存储，支持JPEG、PNG、GIF、WebP格式
// @Tags 上传
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "图片文件 (支持: jpg, jpeg, png, gif, webp, 最大10MB)"
// @Success 200 {object} dto.APIResponse "上传成功，返回文件URL和基本信息"
// @Failure 400 {object} dto.APIResponse "请求参数错误或文件格式不支持"
// @Failure 401 {object} dto.APIResponse "未授权访问，需要Bearer token"
// @Failure 413 {object} dto.APIResponse "文件太大，超过10MB限制"
// @Failure 415 {object} dto.APIResponse "不支持的文件类型"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /upload/image [post]
func (h *UploadHandler) UploadImage(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 获取UserID（认证中间件已经验证）
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 从中间件获取已验证的文件信息（ImageUpload中间件已经做了完整验证）
	file, header, ok := GetUploadFileFromContext(c)
	if !ok {
		return
	}

	fileReader := file.(multipart.File)
	fileHeader := header.(*multipart.FileHeader)

	url, err := svc.UploadImage(ctx, userIDUint, fileReader, fileHeader.Filename, fileHeader.Size)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "上传文件失败")
		return
	}

	dto.SendSuccessResponse(c, dto.UploadResponse{
		URL:      url,
		Filename: fileHeader.Filename,
		Size:     fileHeader.Size,
		FileType: dto.FileType(domainupload.CategoryImage),
	})
}

// DeleteImage @Summary 删除图片
// @Description 删除腾讯云COS上的图片文件
// @Tags 上传
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param url body string true "要删除的文件URL"
// @Success 200 {object} dto.APIResponse "删除成功"
// @Failure 400 {object} dto.APIResponse "请求错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 500 {object} dto.APIResponse "服务器错误"
// @Router /upload/delete [delete]
func (h *UploadHandler) DeleteImage(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	var req struct {
		URL string `json:"url" binding:"required"`
	}

	if !BindJSONRequest(c, &req) {
		return
	}

	if err := svc.DeleteFile(ctx, userIDUint, req.URL); err != nil {
		dto.SendServiceErrorResponse(c, err, "删除文件失败")
		return
	}

	dto.SendSuccessResponse(c, gin.H{"message": "文件删除成功"})
}

// UploadFile @Summary 通用文件上传
// @Description 上传任意支持的文件类型到腾讯云COS
// @Tags 上传
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "要上传的文件"
// @Success 200 {object} dto.APIResponse "上传成功"
// @Failure 400 {object} dto.APIResponse "请求错误"
// @Failure 401 {object} dto.APIResponse "未授权"
// @Failure 413 {object} dto.APIResponse "文件太大"
// @Failure 415 {object} dto.APIResponse "不支持的文件类型"
// @Failure 500 {object} dto.APIResponse "服务器错误"
// @Router /upload/file [post]
func (h *UploadHandler) UploadFile(c *gin.Context) {
	svc := h.requireService(c)
	if svc == nil {
		return
	}
	ctx := c.Request.Context()
	// 获取UserID（认证中间件已经验证）
	userIDUint, ok := RequireAuth(c)
	if !ok {
		return
	}

	// 从中间件获取已验证的文件信息（SmartFileUpload中间件已经做了完整验证）
	file, header, ok := GetUploadFileFromContext(c)
	if !ok {
		return
	}

	category, ok := GetFileCategoryFromContext(c)
	if !ok {
		return
	}

	fileReader := file.(multipart.File)
	fileHeader := header.(*multipart.FileHeader)

	url, err := svc.UploadFile(ctx, userIDUint, fileReader, fileHeader.Filename, fileHeader.Size, category)
	if err != nil {
		dto.SendServiceErrorResponse(c, err, "上传文件失败")
		return
	}

	dto.SendSuccessResponse(c, dto.UploadResponse{
		URL:      url,
		Filename: fileHeader.Filename,
		Size:     fileHeader.Size,
		FileType: dto.FileType(category),
	})
}

// GetSupportedTypes @Summary 获取支持的文件类型
// @Description 获取系统支持的所有文件类型和大小限制
// @Tags 上传
// @Produce json
// @Success 200 {object} dto.APIResponse "支持的文件类型列表"
// @Failure 500 {object} dto.APIResponse "服务器内部错误"
// @Router /upload/supported-types [get]
func (h *UploadHandler) GetSupportedTypes(c *gin.Context) {
	extensionsByCategory := make(map[string][]string)
	maxSizeByCategory := make(map[string]int64)

	for ext, info := range domainupload.SupportedFileTypes {
		extensionsByCategory[info.Category] = append(extensionsByCategory[info.Category], ext)
		if info.MaxSize > maxSizeByCategory[info.Category] {
			maxSizeByCategory[info.Category] = info.MaxSize
		}
	}

	supportedTypes := make(map[string]map[string]interface{})
	for category, extensions := range extensionsByCategory {
		maxSize := maxSizeByCategory[category]
		supportedTypes[category] = map[string]interface{}{
			"extensions":  extensions,
			"max_size":    maxSize,
			"max_size_mb": fmt.Sprintf("%.1fMB", float64(maxSize)/(1<<20)),
		}
	}

	dto.SendSuccessResponse(c, gin.H{
		"supported_types": supportedTypes,
	})
}
