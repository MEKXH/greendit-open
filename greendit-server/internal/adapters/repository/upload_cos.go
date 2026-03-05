// Package repository 上传仓储实现
// 仓储层仅负责文件Content验证（Magic Bytes）与云存储I/O；输入规范化与业务校验由应用层完成
package repository

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	domainupload "greendit-server/internal/domain/upload"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/storage"
	"greendit-server/internal/ports"
)

// uploadRepository 上传仓储的具体实现
type uploadRepository struct {
	cosStorage *storage.COSStorage
}

// NewUploadRepository 创建新的上传仓储实例
func NewUploadRepository(cfg *config.COSConfig) (ports.UploadRepository, error) {
	cosStorage, err := storage.NewCOSStorage(cfg)
	if err != nil {
		serviceErr := newInternalError("初始化COS存储失败", err).WithContext("init_upload_service", 0, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}

	return &uploadRepository{
		cosStorage: cosStorage,
	}, nil
}

// UploadImage 上传图片（流式）
// 前提：应用层已完成文件名、分类与大小校验仓储层仅执行Content嗗测与COS上传
func (s *uploadRepository) UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
	if file == nil {
		return "", newValidationError("上传文件为空")
	}

	_, info, _ := domainupload.GetFileTypeInfo(fileName)

	detectedType, reader, err := sniffContentType(file)
	if err != nil {
		return "", newValidationError("读取文件内容失败")
	}

	if !isAllowedMimeType(detectedType, info.MimeTypes) {
		return "", newValidationError(fmt.Sprintf("文件内容与扩展名不匹配 (检测到: %s)", detectedType))
	}

	key := generateUploadKey(userID, fileName)
	url, err := s.cosStorage.UploadFile(contextOrBackground(ctx), key, reader, detectedType)
	if err != nil {
		serviceErr := newInternalError("上传图片失败", err).WithContext("upload_image", 0, 0)
		serviceErr.LogError()
		return "", serviceErr
	}

	return url, nil
}

// UploadFile 上传文件（流式）
// 前提：应用层已完成文件名、分类校验与大小校验，category 已规范化
func (s *uploadRepository) UploadFile(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error) {
	if file == nil {
		return "", newValidationError("上传文件为空")
	}

	_, info, _ := domainupload.GetFileTypeInfo(fileName)

	detectedType, reader, err := sniffContentType(file)
	if err != nil {
		return "", newValidationError("读取文件内容失败")
	}

	if !isAllowedMimeType(detectedType, info.MimeTypes) {
		return "", newValidationError(fmt.Sprintf("文件内容与扩展名不匹配 (检测到: %s)", detectedType))
	}

	key := generateUploadKeyByCategory(userID, fileName, category)
	url, err := s.cosStorage.UploadFile(contextOrBackground(ctx), key, reader, detectedType)
	if err != nil {
		serviceErr := newInternalError("上传文件失败", err).WithContext("upload_file", 0, 0)
		serviceErr.LogError()
		return "", serviceErr
	}

	return url, nil
}

// DeleteFile 删除文件
// 前提：应用层已校验 fileURL 非空仓储层负责解析 key、验证归属权与执行删除
func (s *uploadRepository) DeleteFile(ctx context.Context, userID uint, fileURL string) error {
	key := extractKeyFromURL(fileURL)
	if key == "" {
		return newValidationError("无效的文件URL")
	}

	if !validateFileOwnership(key, userID) {
		return newForbiddenError("无法删除非本人上传的文件")
	}

	if err := s.cosStorage.DeleteFile(contextOrBackground(ctx), key); err != nil {
		serviceErr := newInternalError("删除文件失败", err).WithContext("delete_file", 0, 0)
		serviceErr.LogError()
		return serviceErr
	}

	return nil
}

// GetSupportedTypes 获取支持的文件类型
func (s *uploadRepository) GetSupportedTypes(ctx context.Context) map[string][]string {
	categoryMap := make(map[string]map[string]struct{})
	for _, info := range domainupload.SupportedFileTypes {
		if _, ok := categoryMap[info.Category]; !ok {
			categoryMap[info.Category] = make(map[string]struct{})
		}
		for _, mime := range info.MimeTypes {
			categoryMap[info.Category][domainupload.NormalizeContentType(mime)] = struct{}{}
		}
	}

	result := make(map[string][]string, len(categoryMap))
	for category, set := range categoryMap {
		types := make([]string, 0, len(set))
		for mime := range set {
			types = append(types, mime)
		}
		result[category] = types
	}

	return result
}

// sniffContentType 读取文件前512字节用于类型检测，并返回可继续读取的Reader
func sniffContentType(reader io.Reader) (string, io.Reader, error) {
	buffer := make([]byte, 512)
	n, err := reader.Read(buffer)
	if err != nil && err != io.EOF {
		return "", nil, err
	}
	buffer = buffer[:n]
	detected := domainupload.NormalizeContentType(http.DetectContentType(buffer))
	return detected, io.MultiReader(bytes.NewReader(buffer), reader), nil
}

// isAllowedMimeType 检查检测到的MIME类型是否在允许列表中，支持通配符匹配
func isAllowedMimeType(detected string, allowed []string) bool {
	detected = domainupload.NormalizeContentType(detected)
	for _, mime := range allowed {
		normalized := domainupload.NormalizeContentType(mime)
		if detected == normalized {
			return true
		}
		if strings.HasSuffix(normalized, "/*") {
			prefix := strings.TrimSuffix(normalized, "/*")
			if strings.HasPrefix(detected, prefix) {
				return true
			}
		}
	}
	return false
}

// validateFileOwnership 验证文件归属权
func validateFileOwnership(key string, userID uint) bool {
	segments := strings.Split(key, "/")
	if len(segments) < 3 {
		return false
	}
	for _, segment := range segments {
		if segment == ".." || segment == "." {
			return false
		}
	}

	expectedSegment := fmt.Sprintf("user_%d", userID)
	return segments[1] == expectedSegment
}

// extractKeyFromURL 从URL中提取文件的key（路径）
func extractKeyFromURL(fileURL string) string {
	parsed, err := url.Parse(fileURL)
	if err != nil || parsed.Path == "" {
		return ""
	}
	return strings.TrimPrefix(parsed.Path, "/")
}

// generateUploadKey 生成图片上传的COS存储路径（格式：images/user_{id}/{timestamp}_{random}.{ext}）
func generateUploadKey(userID uint, originalFilename string) string {
	timestamp := time.Now().Unix()
	extension := strings.ToLower(filepath.Ext(originalFilename))
	return fmt.Sprintf("images/user_%d/%d_%s%s", userID, timestamp, generateRandomString(8), extension)
}

// generateUploadKeyByCategory 按分类生成文件上传的COS存储路径
func generateUploadKeyByCategory(userID uint, originalFilename string, category string) string {
	timestamp := time.Now().Unix()
	extension := strings.ToLower(filepath.Ext(originalFilename))
	return fmt.Sprintf("%s/user_%d/%d_%s%s", category, userID, timestamp, generateRandomString(8), extension)
}

// generateRandomString 生成指定长度的加密安全随机字符串
func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			panic(fmt.Sprintf("failed to generate secure random string: %v", err))
		}
		result[i] = charset[num.Int64()]
	}
	return string(result)
}
