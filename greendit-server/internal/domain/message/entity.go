// Package message 定义消息领域实体与核心行为
package message

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"
)

// 领域约束常量
const (
	// RevokeWindow 消息允许撤回的时间窗口
	RevokeWindow = 2 * time.Minute // 消息可撤回的时间窗口
	// RevokedContent 消息撤回后的替换内容
	RevokedContent = "消息已撤回" // 撤回后替换的内容
	// ContentMaxLength 内容最大长度限制
	ContentMaxLength = 5000 // 消息内容最大长度
	// SubjectMaxLength 主题最大长度限制
	SubjectMaxLength = 200 // 消息主题最大长度
)

// 领域错误（单一真源）
var (
	// ErrRevokeExpired 撤回时间窗口已过时返回的错误
	ErrRevokeExpired = errors.New("超过2分钟，无法撤回")
	// ErrAlreadyRevoked 消息已撤回时返回的错误
	ErrAlreadyRevoked = errors.New("消息已撤回")
	// ErrInvalidRecipient 接收者不合法时返回的错误
	ErrInvalidRecipient = errors.New("不允许向自己发送私信")
	// ErrContentEmpty 消息内容为空时返回的错误
	ErrContentEmpty = errors.New("消息内容不能为空")
	// ErrContentTooLong 内容过长时返回的错误
	ErrContentTooLong = errors.New("消息内容长度过限")
	// ErrSubjectTooLong 主题过长时返回的错误
	ErrSubjectTooLong = errors.New("消息主题长度过限")
)

// Validate 校验消息基本信息
func (m *Message) Validate() error {
	if m == nil {
		return nil
	}
	if err := ValidateContent(m.Content); err != nil {
		return err
	}
	if utf8.RuneCountInString(m.Subject) > SubjectMaxLength {
		return ErrSubjectTooLong
	}
	return ValidateRecipient(m.SenderID, m.RecipientID)
}

// ValidateContent 校验消息内容
func ValidateContent(content string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(content))
	if length == 0 {
		return ErrContentEmpty
	}
	if length > ContentMaxLength {
		return ErrContentTooLong
	}
	return nil
}

// MarkAsRead 标记消息为已读
func (m *Message) MarkAsRead(now time.Time) bool {
	if m == nil || m.IsRead {
		return false
	}
	m.IsRead = true
	m.ReadAt = &now
	return true
}

// MarkAsDelivered 标记消息为已送达
func (m *Message) MarkAsDelivered(now time.Time) bool {
	if m == nil || m.IsDelivered {
		return false
	}
	m.IsDelivered = true
	m.DeliveredAt = &now
	return true
}

// CanRevoke 判断消息是否可撤回
func (m *Message) CanRevoke(now time.Time) error {
	if m == nil {
		return nil
	}
	if m.IsRevoked {
		return ErrAlreadyRevoked
	}
	if now.Sub(m.CreatedAt) > RevokeWindow {
		return ErrRevokeExpired
	}
	return nil
}

// Revoke 撤回消息并更新状态
func (m *Message) Revoke(now time.Time, revokedBy uint, reason string) error {
	if err := m.CanRevoke(now); err != nil {
		return err
	}
	m.IsRevoked = true
	m.RevokedAt = &now
	m.RevokedBy = revokedBy
	m.RevokeReason = strings.TrimSpace(reason)
	m.Content = RevokedContent
	m.UpdatedAt = now
	return nil
}

// ValidateRecipient 校验是否可以发送给接收者
func ValidateRecipient(senderID, recipientID uint) error {
	if senderID == recipientID {
		return ErrInvalidRecipient
	}
	return nil
}

// RevokeThreshold 返回可撤回消息的最早创建时间
func RevokeThreshold(now time.Time) time.Time {
	return now.Add(-RevokeWindow)
}
