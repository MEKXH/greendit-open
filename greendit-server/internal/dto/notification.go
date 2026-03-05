// Package dto 通知相关的数据传输对象
package dto

// CreateNotificationRequest 创建通知请求结构体
// 定义创建Notification时需要提供的数据
type CreateNotificationRequest struct {
	Title    string                 `json:"title" binding:"required" example:"New comment on your post"`         // 通知标题（必填）
	Content  string                 `json:"content" binding:"required" example:"User123 commented on your post"` // 通知内容（必填）
	Type     string                 `json:"type" binding:"required" example:"comment"`                           // 通知类型（必填）
	Priority int                    `json:"priority" example:"1"`                                                // 优先级（可选，默认0）
	Metadata map[string]interface{} `json:"metadata" example:"{\"post_id\":123}"`                                // 元数据（可选）
}

// BulkOperationRequest 批量通知操作请求结构体
// 用于批量标记Read或删除Notification
type BulkOperationRequest struct {
	NotificationIDs []uint `json:"notification_ids" binding:"required"` // 通知ID列表（必填）
}

// BroadcastNotificationRequest 广播通知请求结构体
// 用于向多个User或所有User发送Notification
type BroadcastNotificationRequest struct {
	Title    string                 `json:"title" binding:"required" example:"System Maintenance Notice"`    // 通知标题（必填）
	Content  string                 `json:"content" binding:"required" example:"The system will be down..."` // 通知内容（必填）
	Type     string                 `json:"type" binding:"required" example:"system"`                        // 通知类型（必填）
	Priority int                    `json:"priority" example:"2"`                                            // 优先级（可选）
	Metadata map[string]interface{} `json:"metadata"`                                                        // 元数据（可选）
	UserIDs  []uint                 `json:"user_ids"`                                                        // 目标用户ID列表（可选，为空则广播给所有用户）
}

// NotificationSettingsRequest 通知设置请求结构体
// 用于更新User的Notification偏好设置
type NotificationSettingsRequest struct {
	Settings map[string]bool `json:"settings" binding:"required"` // 通知设置（必填）
}

// NotificationResponse 通知响应结构体
// 用于返回Notification的详细信息
type NotificationResponse struct {
	ID               uint                   `json:"id" example:"1"`                                  // 通知ID
	Title            string                 `json:"title" example:"New follower"`                    // 通知标题
	Content          string                 `json:"content" example:"User123 started following you"` // 通知内容
	Type             string                 `json:"type" example:"follow"`                           // 通知类型
	IsRead           bool                   `json:"is_read" example:"false"`                         // 是否已读
	CreatedAt        string                 `json:"created_at" example:"2024-01-15T10:30:00Z"`       // 创建时间
	ReadAt           *string                `json:"read_at,omitempty"`                               // 已读时间（可选）
	UpdatedAt        *string                `json:"updated_at,omitempty"`                            // 更新时间（可选）
	Priority         int                    `json:"priority" example:"1"`                            // 优先级
	Metadata         map[string]interface{} `json:"metadata,omitempty"`                              // 元数据（可选）
	RelatedPostID    *uint                  `json:"related_post_id,omitempty"`                       // 关联帖子ID（可选）
	RelatedCommentID *uint                  `json:"related_comment_id,omitempty"`                    // 关联评论ID（可选）
}

// NotificationStatsResponse 通知统计响应结构体
// 用于返回User的Notification统计信息
type NotificationStatsResponse struct {
	TotalNotifications  int            `json:"total_notifications" example:"150"` // 总通知数
	UnreadNotifications int            `json:"unread_notifications" example:"25"` // 未读通知数
	NotificationsByType map[string]int `json:"notifications_by_type"`             // 按类型分组的通知数
}
