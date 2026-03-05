// Package upload 定义上传领域实体与核心行为
package upload

import (
	"errors"
	"strings"
)

// 文件分类常量
const (
	// CategoryImage 图片文件分类
	CategoryImage = "image"
	// CategoryDocument 文档文件分类
	CategoryDocument = "document"
	// CategoryVideo 视频文件分类
	CategoryVideo = "video"
	// CategoryAudio 音频文件分类
	CategoryAudio = "audio"
	// CategoryArchive 压缩包文件分类
	CategoryArchive = "archive"
)

// 领域错误（单一真源）
var (
	// ErrFileNameEmpty 文件名为空时返回的错误
	ErrFileNameEmpty = errors.New("文件名不能为空")
	// ErrCategoryEmpty 文件分类为空时返回的错误
	ErrCategoryEmpty = errors.New("缺少文件分类")
	// ErrCategoryInvalid 分类无效时返回的错误
	ErrCategoryInvalid = errors.New("文件分类不合法")
)

// allowedCategories 合法的文件分类集合
var allowedCategories = map[string]struct{}{
	CategoryImage:    {},
	CategoryDocument: {},
	CategoryVideo:    {},
	CategoryAudio:    {},
	CategoryArchive:  {},
}

// NormalizeCategory 规范化分类
func NormalizeCategory(category string) string {
	return strings.ToLower(strings.TrimSpace(category))
}

// NormalizeFileName 规范化文件名
func NormalizeFileName(fileName string) string {
	return strings.TrimSpace(fileName)
}

// ValidateFileName 校验文件名
func ValidateFileName(fileName string) error {
	if NormalizeFileName(fileName) == "" {
		return ErrFileNameEmpty
	}
	return nil
}

// ValidateCategory 校验文件分类
func ValidateCategory(category string) error {
	normalized := NormalizeCategory(category)
	if normalized == "" {
		return ErrCategoryEmpty
	}
	if _, ok := allowedCategories[normalized]; !ok {
		return ErrCategoryInvalid
	}
	return nil
}

// IsCategoryMatch 判断分类是否匹配
func IsCategoryMatch(expected, actual string) bool {
	return NormalizeCategory(expected) == NormalizeCategory(actual)
}
