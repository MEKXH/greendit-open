// Package upload 定义文件上传相关的领域类型与校验规则
package upload

import (
	"path/filepath"
	"strings"
)

// FileTypeInfo 文件类型信息
type FileTypeInfo struct {
	MaxSize   int64    // 最大文件大小（字节）
	Category  string   // 文件分类
	MimeTypes []string // 支持的 MIME 类型列表
}

// SupportedFileTypes 定义支持的文件类型配置
var SupportedFileTypes = map[string]FileTypeInfo{
	".jpg":  {10 << 20, CategoryImage, []string{"image/jpeg"}},
	".jpeg": {10 << 20, CategoryImage, []string{"image/jpeg"}},
	".png":  {10 << 20, CategoryImage, []string{"image/png"}},
	".gif":  {10 << 20, CategoryImage, []string{"image/gif"}},
	".webp": {10 << 20, CategoryImage, []string{"image/webp"}},
	".bmp":  {10 << 20, CategoryImage, []string{"image/bmp"}},

	".pdf":  {50 << 20, CategoryDocument, []string{"application/pdf"}},
	".doc":  {50 << 20, CategoryDocument, []string{"application/msword", "application/x-ole-storage"}},
	".docx": {50 << 20, CategoryDocument, []string{"application/vnd.openxmlformats-officedocument.wordprocessingml.document", "application/zip"}},
	".xls":  {50 << 20, CategoryDocument, []string{"application/vnd.ms-excel", "application/x-ole-storage"}},
	".xlsx": {50 << 20, CategoryDocument, []string{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", "application/zip"}},
	".ppt":  {50 << 20, CategoryDocument, []string{"application/vnd.ms-powerpoint", "application/x-ole-storage"}},
	".pptx": {50 << 20, CategoryDocument, []string{"application/vnd.openxmlformats-officedocument.presentationml.presentation", "application/zip"}},
	".txt":  {10 << 20, CategoryDocument, []string{"text/plain; charset=utf-8", "text/plain"}},

	".mp4": {500 << 20, CategoryVideo, []string{"video/mp4"}},
	".avi": {500 << 20, CategoryVideo, []string{"video/x-msvideo", "application/octet-stream"}},
	".mov": {500 << 20, CategoryVideo, []string{"video/quicktime"}},
	".wmv": {500 << 20, CategoryVideo, []string{"video/x-ms-wmv", "application/octet-stream"}},
	".flv": {500 << 20, CategoryVideo, []string{"video/x-flv", "application/octet-stream"}},
	".mkv": {500 << 20, CategoryVideo, []string{"video/x-matroska", "application/octet-stream"}},

	".mp3":  {50 << 20, CategoryAudio, []string{"audio/mpeg"}},
	".wav":  {100 << 20, CategoryAudio, []string{"audio/wav", "audio/x-wav"}},
	".flac": {100 << 20, CategoryAudio, []string{"audio/flac"}},
	".aac":  {50 << 20, CategoryAudio, []string{"audio/aac"}},
	".ogg":  {50 << 20, CategoryAudio, []string{"audio/ogg"}},

	".zip": {100 << 20, CategoryArchive, []string{"application/zip"}},
	".rar": {100 << 20, CategoryArchive, []string{"application/vnd.rar", "application/x-rar-compressed"}},
	".7z":  {100 << 20, CategoryArchive, []string{"application/x-7z-compressed"}},
	".tar": {100 << 20, CategoryArchive, []string{"application/x-tar"}},
	".gz":  {100 << 20, CategoryArchive, []string{"application/gzip", "application/x-gzip"}},
}

// NormalizeContentType 规范化 MIME 类型（剥离参数）
func NormalizeContentType(contentType string) string {
	if idx := strings.Index(contentType, ";"); idx != -1 {
		return strings.TrimSpace(contentType[:idx])
	}
	return contentType
}

// GetFileTypeInfo 根据文件名返回类型信息
func GetFileTypeInfo(filename string) (string, FileTypeInfo, bool) {
	ext := strings.ToLower(filepath.Ext(filename))
	info, ok := SupportedFileTypes[ext]
	return ext, info, ok
}

// GetFileTypeInfoByExt 根据扩展名返回类型信息
func GetFileTypeInfoByExt(ext string) (FileTypeInfo, bool) {
	ext = strings.ToLower(ext)
	info, ok := SupportedFileTypes[ext]
	return info, ok
}
