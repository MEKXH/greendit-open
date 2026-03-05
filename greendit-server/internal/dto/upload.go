// Package dto 文件上传相关的数据传输对象
package dto

// FileType 文件类型定义（用于分类）
type FileType string

// UploadResponse 文件上传响应结构体
// 用于返回文件上传的结果
type UploadResponse struct {
	URL      string   `json:"url" example:"https://example.com/uploads/image.jpg"` // 文件访问URL
	Filename string   `json:"filename" example:"image.jpg"`                        // 文件名
	Size     int64    `json:"size" example:"1024000"`                              // 文件大小（字节）
	FileType FileType `json:"file_type" example:"image"`                           // 文件类型分类（image, video, document等）
}

// DeleteFileRequest 删除文件请求结构体
// 定义删除文件时需要提供的数据
type DeleteFileRequest struct {
	URL string `json:"url" binding:"required" example:"https://example.com/uploads/image.jpg"` // 文件URL（必填）
}

// SupportedTypesResponse 支持的文件类型响应结构体
// 用于返回系统支持的文件类型列表
type SupportedTypesResponse struct {
	Images    []string         `json:"images" example:"[\"jpg\",\"jpeg\",\"png\",\"gif\",\"webp\"]"` // 支持的图片格式
	Videos    []string         `json:"videos" example:"[\"mp4\",\"avi\",\"mov\",\"webm\"]"`          // 支持的视频格式
	Documents []string         `json:"documents" example:"[\"pdf\",\"doc\",\"docx\",\"txt\"]"`       // 支持的文档格式
	Audio     []string         `json:"audio" example:"[\"mp3\",\"wav\",\"ogg\"]"`                    // 支持的音频格式
	MaxSizes  map[string]int64 `json:"max_sizes" example:"{\"image\":10485760,\"video\":104857600}"` // 各类型最大文件大小（字节）
}
