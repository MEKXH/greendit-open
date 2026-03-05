// Package comment 定义评论领域实体与核心行为
package comment

import (
	"errors"
	"unicode/utf8"
)

// 领域约束常量
const (
	// MaxDepth 评论允许的最大嵌套层级
	MaxDepth = 10 // 评论最大嵌套深度
	// ContentMinLength 内容最小长度限制
	ContentMinLength = 1 // 评论内容最小长度
	// ContentMaxLength 内容最大长度限制
	ContentMaxLength = 5000 // 评论内容最大长度
)

// 领域错误（单一真源）
var (
	// ErrMaxDepthExceeded 评论嵌套层级超过限制时返回的错误
	ErrMaxDepthExceeded = errors.New("评论嵌套层数过深，最多支持10层")
	// ErrContentEmpty 评论内容为空时返回的错误
	ErrContentEmpty = errors.New("评论内容不能为空")
	// ErrContentTooLong 内容过长时返回的错误
	ErrContentTooLong = errors.New("评论内容长度超限")
)

// Comment 评论领域实体（聚合根）
// 该实体不依赖任何基础设施或框架类型
type Comment struct {
	ID       uint   // 评论ID
	Content  string // 评论内容
	Depth    int    // 评论嵌套深度（0表示顶层评论）
	ParentID *uint  // 父评论ID（用于回复）
	PostID   uint   // 所属帖子ID
	UserID   uint   // 评论者ID
}

// ValidateContent 校验评论内容
func ValidateContent(content string) error {
	length := utf8.RuneCountInString(content)
	if length < ContentMinLength {
		return ErrContentEmpty
	}
	if length > ContentMaxLength {
		return ErrContentTooLong
	}
	return nil
}

// IsReply 判断是否为回复评论
func (c *Comment) IsReply() bool {
	return c != nil && c.ParentID != nil
}

// ResetDepth 将评论深度重置为顶层
func (c *Comment) ResetDepth() {
	if c == nil {
		return
	}
	c.Depth = 0
}

// ApplyParentDepth 根据父评论深度计算当前评论深度
func (c *Comment) ApplyParentDepth(parentDepth int) error {
	if c == nil {
		return nil
	}
	if parentDepth >= MaxDepth {
		return ErrMaxDepthExceeded
	}
	c.Depth = parentDepth + 1
	return nil
}
