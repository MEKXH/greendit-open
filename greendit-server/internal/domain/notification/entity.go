// Package notification 定义通知领域实体与核心行为
package notification

import (
	"errors"
	"time"
	"unicode/utf8"
)

// 领域约束常量
const (
	// MaxPriority 通知优先级上限
	MaxPriority = 2 // 最大优先级
	// MinPriority 通知优先级下限
	MinPriority = -2 // 最小优先级
	// TitleMaxLength 标题最大长度限制
	TitleMaxLength = 200 // 通知标题最大长度
	// ContentMaxLength 内容最大长度限制
	ContentMaxLength = 2000 // 通知内容最大长度
)

// 领域错误（单一真源）
var (
	// ErrTitleEmpty 标题为空时返回的错误
	ErrTitleEmpty = errors.New("通知标题不能为空")
	// ErrTitleTooLong 标题过长时返回的错误
	ErrTitleTooLong = errors.New("通知标题长度超限")
	// ErrContentEmpty 内容为空时返回的错误
	ErrContentEmpty = errors.New("通知内容不能为空")
	// ErrContentTooLong 内容过长时返回的错误
	ErrContentTooLong = errors.New("通知内容长度超限")
)

// Validate 校验通知基本信息
func (n *Notification) Validate() error {
	if n == nil {
		return nil
	}
	titleLen := utf8.RuneCountInString(n.Title)
	if titleLen == 0 {
		return ErrTitleEmpty
	}
	if titleLen > TitleMaxLength {
		return ErrTitleTooLong
	}

	contentLen := utf8.RuneCountInString(n.Content)
	if contentLen == 0 {
		return ErrContentEmpty
	}
	if contentLen > ContentMaxLength {
		return ErrContentTooLong
	}
	return nil
}

// ClampPriority 将优先级限制在区间内
func ClampPriority(priority int) int {
	if priority > MaxPriority {
		return MaxPriority
	}
	if priority < MinPriority {
		return MinPriority
	}
	return priority
}

// MarkAsRead 标记通知为已读
func (n *Notification) MarkAsRead(now time.Time) bool {
	if n == nil || n.IsRead {
		return false
	}
	n.IsRead = true
	n.ReadAt = &now
	return true
}

// IsHighPriority 判断是否为高优先级通知
func (n *Notification) IsHighPriority() bool {
	if n == nil {
		return false
	}
	return n.Priority > 0
}

// IsSystemNotification 判断是否为系统通知
func (n *Notification) IsSystemNotification() bool {
	if n == nil {
		return false
	}
	return n.Type == NotificationTypeSystem || n.Type == NotificationTypeWelcome || n.Type == NotificationTypeModeration
}

// ApplyPriorityClamp 规范化优先级
func (n *Notification) ApplyPriorityClamp() {
	if n == nil {
		return
	}
	n.Priority = ClampPriority(n.Priority)
}
