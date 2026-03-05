// Package models 消息附件模型定义
package models

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// MessageAttachment 消息附件模型
// 用于存储Message中的文件附件信息，支持图片、文档、视频等多种类型
type MessageAttachment struct {
	// 基础字段
	ID        uint   `json:"id" gorm:"primaryKey"`                        // 附件唯一标识ID
	MessageID uint   `json:"message_id" gorm:"not null;index"`            // 关联的消息ID
	FileName  string `json:"file_name" gorm:"not null;type:varchar(255)"` // 原始文件名
	FileSize  int64  `json:"file_size" gorm:"not null"`                   // 文件大小（字节）
	FileType  string `json:"file_type" gorm:"not null;type:varchar(100)"` // 文件类型（MIME类型）
	FileUrl   string `json:"file_url" gorm:"not null;type:varchar(500)"`  // 文件访问URL
	ThumbUrl  string `json:"thumb_url" gorm:"type:varchar(500)"`          // 缩略图URL（图片/视频专用）

	// 文件分类和元数据
	Category string `json:"category" gorm:"type:varchar(50);index"` // 文件分类（image/document/video/audio/other）
	Width    *int   `json:"width,omitempty"`                        // 图片/视频宽度
	Height   *int   `json:"height,omitempty"`                       // 图片/视频高度
	Duration *int   `json:"duration,omitempty"`                     // 音频/视频时长（秒）
	Metadata string `json:"metadata,omitempty" gorm:"type:text"`    // 额外元数据（JSON格式）

	// 状态字段
	IsProcessed   bool   `json:"is_processed" gorm:"default:false"`      // 是否已处理（转码、压缩等）
	ProcessStatus string `json:"process_status" gorm:"type:varchar(20)"` // 处理状态（pending/processing/completed/failed）

	// 安全字段
	IsScanned  bool   `json:"is_scanned" gorm:"default:false"`                // 是否已扫描病毒
	IsSafe     bool   `json:"is_safe" gorm:"default:true"`                    // 是否安全
	ScanResult string `json:"scan_result,omitempty" gorm:"type:varchar(100)"` // 病毒扫描结果

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at" gorm:"index"` // 创建时间
	UpdatedAt time.Time      `json:"updated_at"`              // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`          // 软删除时间戳

	// 关联关系
	Message *Message `json:"message,omitempty" gorm:"foreignKey:MessageID"` // 关联的消息
}

// TableName 指定表名
func (MessageAttachment) TableName() string {
	return "message_attachments"
}

// GetFileExtension 获取文件扩展名
func (ma *MessageAttachment) GetFileExtension() string {
	// 从文件名中提取扩展名
	for i := len(ma.FileName) - 1; i >= 0; i-- {
		if ma.FileName[i] == '.' {
			return ma.FileName[i+1:]
		}
	}
	return ""
}

// IsImage 检查是否为图片文件
func (ma *MessageAttachment) IsImage() bool {
	return ma.Category == "image" || ma.FileType == "image/jpeg" ||
		ma.FileType == "image/png" || ma.FileType == "image/gif" ||
		ma.FileType == "image/webp"
}

// IsVideo 检查是否为视频文件
func (ma *MessageAttachment) IsVideo() bool {
	return ma.Category == "video" || ma.FileType == "video/mp4" ||
		ma.FileType == "video/avi" || ma.FileType == "video/mov" ||
		ma.FileType == "video/wmv"
}

// IsAudio 检查是否为音频文件
func (ma *MessageAttachment) IsAudio() bool {
	return ma.Category == "audio" || ma.FileType == "audio/mp3" ||
		ma.FileType == "audio/wav" || ma.FileType == "audio/flac" ||
		ma.FileType == "audio/aac"
}

// IsDocument 检查是否为文档文件
func (ma *MessageAttachment) IsDocument() bool {
	return ma.Category == "document" || ma.FileType == "application/pdf" ||
		ma.FileType == "application/msword" ||
		ma.FileType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document" ||
		ma.FileType == "application/vnd.ms-excel" ||
		ma.FileType == "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
}

// GetHumanReadableSize 获取人类可读的文件大小
func (ma *MessageAttachment) GetHumanReadableSize() string {
	const unit = 1024
	if ma.FileSize < unit {
		return "< 1 KB"
	}
	div, exp := int64(unit), 0
	for n := ma.FileSize / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(ma.FileSize)/float64(div), "KMGTPE"[exp])
}

// CanPreview 检查是否可以预览
func (ma *MessageAttachment) CanPreview() bool {
	return ma.IsImage() || ma.IsVideo() || ma.IsAudio() || ma.IsDocument()
}

// RequiresDownload 检查是否需要下载后查看
func (ma *MessageAttachment) RequiresDownload() bool {
	return !ma.CanPreview() || ma.FileSize > 10*1024*1024 // 10MB以上建议下载
}

// SetProcessingStatus 设置处理状态
func (ma *MessageAttachment) SetProcessingStatus(status string) {
	ma.ProcessStatus = status
	ma.IsProcessed = status == "completed"
	ma.UpdatedAt = time.Now()
}

// SetScanResult 设置病毒扫描结果
func (ma *MessageAttachment) SetScanResult(safe bool, result string) {
	ma.IsScanned = true
	ma.IsSafe = safe
	ma.ScanResult = result
	ma.UpdatedAt = time.Now()
}

// AttachmentQuery 附件查询构建器
type AttachmentQuery struct {
	db          *gorm.DB
	messageID   *uint
	category    *string
	fileType    *string
	minSize     *int64
	maxSize     *int64
	isProcessed *bool
	isSafe      *bool
}

// NewAttachmentQuery 创建附件查询构建器
func NewAttachmentQuery(db *gorm.DB) *AttachmentQuery {
	return &AttachmentQuery{db: db}
}

// ByMessageID 按消息ID筛选
func (q *AttachmentQuery) ByMessageID(messageID uint) *AttachmentQuery {
	q.messageID = &messageID
	return q
}

// ByCategory 按分类筛选
func (q *AttachmentQuery) ByCategory(category string) *AttachmentQuery {
	q.category = &category
	return q
}

// ByFileType 按文件类型筛选
func (q *AttachmentQuery) ByFileType(fileType string) *AttachmentQuery {
	q.fileType = &fileType
	return q
}

// BySizeRange 按大小范围筛选
func (q *AttachmentQuery) BySizeRange(minSize, maxSize int64) *AttachmentQuery {
	q.minSize = &minSize
	q.maxSize = &maxSize
	return q
}

// ByProcessedStatus 按处理状态筛选
func (q *AttachmentQuery) ByProcessedStatus(processed bool) *AttachmentQuery {
	q.isProcessed = &processed
	return q
}

// BySafeStatus 按安全状态筛选
func (q *AttachmentQuery) BySafeStatus(safe bool) *AttachmentQuery {
	q.isSafe = &safe
	return q
}

// Build 构建查询
func (q *AttachmentQuery) Build() *gorm.DB {
	query := q.db.Model(&MessageAttachment{})

	if q.messageID != nil {
		query = query.Where("message_id = ?", *q.messageID)
	}
	if q.category != nil {
		query = query.Where("category = ?", *q.category)
	}
	if q.fileType != nil {
		query = query.Where("file_type = ?", *q.fileType)
	}
	if q.minSize != nil {
		query = query.Where("file_size >= ?", *q.minSize)
	}
	if q.maxSize != nil {
		query = query.Where("file_size <= ?", *q.maxSize)
	}
	if q.isProcessed != nil {
		query = query.Where("is_processed = ?", *q.isProcessed)
	}
	if q.isSafe != nil {
		query = query.Where("is_safe = ?", *q.isSafe)
	}

	return query
}

// AttachmentStats 附件统计信息
type AttachmentStats struct {
	TotalCount    int64            `json:"total_count"`    // 总数量
	TotalSize     int64            `json:"total_size"`     // 总大小
	CategoryStats map[string]int64 `json:"category_stats"` // 分类统计
	TypeStats     map[string]int64 `json:"type_stats"`     // 类型统计
	SizeStats     map[string]int64 `json:"size_stats"`     // 大小分布统计
}

// GetAttachmentStats 获取附件统计信息
func GetAttachmentStats(db *gorm.DB, messageID *uint) (*AttachmentStats, error) {
	stats := &AttachmentStats{
		CategoryStats: make(map[string]int64),
		TypeStats:     make(map[string]int64),
		SizeStats:     make(map[string]int64),
	}

	query := db.Model(&MessageAttachment{})
	if messageID != nil {
		query = query.Where("message_id = ?", *messageID)
	}

	// 总数量和大小
	query.Count(&stats.TotalCount)
	query.Select("COALESCE(SUM(file_size), 0)").Scan(&stats.TotalSize)

	// 分类统计
	var categoryResults []struct {
		Category string
		Count    int64
	}
	query.Select("category, COUNT(*) as count").
		Group("category").Scan(&categoryResults)

	for _, result := range categoryResults {
		stats.CategoryStats[result.Category] = result.Count
	}

	// 类型统计
	var typeResults []struct {
		FileType string
		Count    int64
	}
	query.Select("file_type, COUNT(*) as count").
		Group("file_type").Scan(&typeResults)

	for _, result := range typeResults {
		stats.TypeStats[result.FileType] = result.Count
	}

	// 大小分布统计
	sizeRanges := []struct {
		Name  string
		Min   int64
		Max   int64
		Limit int64
	}{
		{"small", 0, 1024 * 1024, 1 * 1024 * 1024},                        // < 1MB
		{"medium", 1024 * 1024, 10 * 1024 * 1024, 10 * 1024 * 1024},       // 1MB - 10MB
		{"large", 10 * 1024 * 1024, 100 * 1024 * 1024, 100 * 1024 * 1024}, // 10MB - 100MB
		{"huge", 100 * 1024 * 1024, 9223372036854775807, 0},               // > 100MB
	}

	for _, sizeRange := range sizeRanges {
		var count int64
		q := query.Where("file_size >= ? AND file_size < ?", sizeRange.Min, sizeRange.Max)
		if sizeRange.Limit > 0 {
			q = q.Limit(int(sizeRange.Limit))
		}
		q.Count(&count)
		stats.SizeStats[sizeRange.Name] = count
	}

	return stats, nil
}
