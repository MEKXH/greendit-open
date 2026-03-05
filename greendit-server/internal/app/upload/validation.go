// Package upload 提供上传相关的应用层服务与用例实现
// 包含图片和文件上传的输入校验逻辑
package upload

import (
	"fmt"
	"strings"

	domainupload "greendit-server/internal/domain/upload"
	"greendit-server/internal/errx"
)

// ImageInput 图片上传用例的输入参数
type ImageInput struct {
	FileName string
	Size     int64
}

// FileInput 通用文件上传用例的输入参数
type FileInput struct {
	FileName string
	Size     int64
	Category string
}

// validateImageInput 校验图片上传输入
// 规范化文件名 → 查询文件类型信息 → 确认为图片分类 → 校验文件大小
func validateImageInput(input ImageInput) error {
	fileName := domainupload.NormalizeFileName(input.FileName)
	if err := domainupload.ValidateFileName(fileName); err != nil {
		return errx.NewValidationError(err.Error())
	}

	_, info, ok := domainupload.GetFileTypeInfo(fileName)
	if !ok || info.Category != domainupload.CategoryImage {
		ext := extractExt(fileName)
		return errx.NewValidationError(fmt.Sprintf("不支持的图片格式: %s", ext))
	}

	if input.Size > 0 && input.Size > info.MaxSize {
		return errx.NewValidationError(fmt.Sprintf("图片文件大小不能超过%dMB", info.MaxSize/(1024*1024)))
	}

	return nil
}

// validateFileInput 校验通用文件上传输入
// 规范化文件名和分类 → 校验分类合法性 → 查询文件类型信息 → 确认分类匹配 → 校验文件大小
func validateFileInput(input FileInput) error {
	fileName := domainupload.NormalizeFileName(input.FileName)
	if err := domainupload.ValidateFileName(fileName); err != nil {
		return errx.NewValidationError(err.Error())
	}

	normalizedCategory := domainupload.NormalizeCategory(input.Category)
	if err := domainupload.ValidateCategory(normalizedCategory); err != nil {
		return errx.NewValidationError(err.Error())
	}

	_, info, ok := domainupload.GetFileTypeInfo(fileName)
	if !ok {
		ext := extractExt(fileName)
		return errx.NewValidationError(fmt.Sprintf("不支持的文件格式: %s", ext))
	}

	if !domainupload.IsCategoryMatch(info.Category, normalizedCategory) {
		return errx.NewValidationError("文件类型与分类不匹配")
	}

	if input.Size > 0 && input.Size > info.MaxSize {
		return errx.NewValidationError(fmt.Sprintf("文件大小不能超过%dMB", info.MaxSize/(1024*1024)))
	}

	return nil
}

// validateDeleteInput 校验删除文件输入
func validateDeleteInput(fileURL string) error {
	if strings.TrimSpace(fileURL) == "" {
		return errx.NewValidationError("无效的文件URL")
	}
	return nil
}

// extractExt 提取ext
func extractExt(fileName string) string {
	if i := strings.LastIndex(fileName, "."); i >= 0 {
		return fileName[i:]
	}
	return ""
}
