// Package tag 定义标签领域实体与核心行为
package tag

import (
	"errors"
	"strings"
)

// NameMaxLength 标签名称最大长度
const NameMaxLength = 50

// 领域错误（单一真源）
var (
	// ErrNameEmpty 标签名称为空时返回的错误
	ErrNameEmpty = errors.New("标签名称不能为空")
	// ErrNameTooLong 名称过长时返回的错误
	ErrNameTooLong = errors.New("标签名称不能超过50个字符")
)

// NormalizeName 将标签名称规范化
func NormalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// NormalizeQuery 将标签搜索词规范化
func NormalizeQuery(query string) string {
	return strings.ToLower(strings.TrimSpace(query))
}

// NormalizeColor 将颜色字段规范化
func NormalizeColor(color string) string {
	return strings.TrimSpace(color)
}

// NormalizeDescription 将描述字段规范化
func NormalizeDescription(description string) string {
	return strings.TrimSpace(description)
}

// ValidateName 校验标签名称是否合法
func ValidateName(name string) error {
	normalized := NormalizeName(name)
	if normalized == "" {
		return ErrNameEmpty
	}
	if len(normalized) > NameMaxLength {
		return ErrNameTooLong
	}
	return nil
}

// ApplyNormalizedName 规范化标签名称
func (t *Tag) ApplyNormalizedName() {
	if t == nil {
		return
	}
	t.Name = NormalizeName(t.Name)
}

// ApplyNormalizedMeta 规范化标签元信息
func (t *Tag) ApplyNormalizedMeta() {
	if t == nil {
		return
	}
	t.Color = NormalizeColor(t.Color)
	t.Description = NormalizeDescription(t.Description)
}

// ValidateName 校验标签名称是否合法
func (t *Tag) ValidateName() error {
	if t == nil {
		return nil
	}
	return ValidateName(t.Name)
}
