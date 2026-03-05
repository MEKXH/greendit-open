// Package community 定义社区领域实体与核心行为
package community

import (
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"
)

// 领域约束常量
const (
	// NameMinLength 名称最小长度限制
	NameMinLength = 3 // 社区名称最小长度
	// NameMaxLength 名称最大长度限制
	NameMaxLength = 21 // 社区名称最大长度
	// TitleMaxLength 标题最大长度限制
	TitleMaxLength = 100 // 社区标题最大长度
	// DescriptionMaxLength 描述最大长度限制
	DescriptionMaxLength = 2000 // 社区描述最大长度
	// RulesMaxLength 规则最大长度限制
	RulesMaxLength = 5000 // 社区规则最大长度
)

// 领域错误（单一真源）
var (
	// ErrNameLengthInvalid 名称长度无效时返回的错误
	ErrNameLengthInvalid = errors.New("社区名称长度必须在3-21字符之间")
	// ErrNameCharInvalid 名称字符不合法时返回的错误
	ErrNameCharInvalid = errors.New("社区名称只能包含字母、数字、下划线、连字符和中文字符")
	// ErrNamePrefixInvalid 名称前缀不合法时返回的错误
	ErrNamePrefixInvalid = errors.New("社区名称必须以字母或中文开头")
	// ErrNameReserved 命中保留名称时返回的错误
	ErrNameReserved = errors.New("社区名称不能使用保留字")
	// ErrPrivateSubscribe 尝试订阅私有社区时返回的错误
	ErrPrivateSubscribe = errors.New("私有社区需要邀请才能订阅")
	// ErrTitleTooLong 标题过长时返回的错误
	ErrTitleTooLong = errors.New("社区标题长度超限")
	// ErrDescriptionTooLong 描述过长时返回的错误
	ErrDescriptionTooLong = errors.New("社区描述长度超限")
	// ErrRulesTooLong 规则过长时返回的错误
	ErrRulesTooLong = errors.New("社区规则长度超限")
	// ErrNoValidUpdateField 缺少可更新字段时返回的错误
	ErrNoValidUpdateField = errors.New("没有有效的更新字段")
	// ErrTitleEmpty 标题为空时返回的错误
	ErrTitleEmpty = errors.New("社区标题不能为空")
)

// CommunityName格式校验正则
var (
	communityNameAllowedRegexp = regexp.MustCompile(`^[a-z0-9_\-\x{4e00}-\x{9fff}]+$`)
	communityNamePrefixRegexp  = regexp.MustCompile(`^[a-z\x{4e00}-\x{9fff}]`)
)

// reservedCommunityNames 保留的社区名称集合，不允许用户使用
var reservedCommunityNames = map[string]struct{}{
	"admin":       {},
	"api":         {},
	"www":         {},
	"mail":        {},
	"ftp":         {},
	"localhost":   {},
	"test":        {},
	"user":        {},
	"users":       {},
	"post":        {},
	"posts":       {},
	"comment":     {},
	"comments":    {},
	"community":   {},
	"communities": {},
	"auth":        {},
	"login":       {},
	"register":    {},
	"settings":    {},
	"help":        {},
	"about":       {},
	"contact":     {},
	"support":     {},
	"blog":        {},
	"news":        {},
	"popular":     {},
	"hot":         {},
	"trending":    {},
	"new":         {},
	"top":         {},
	"all":         {},
}

// AllowedUpdateFields 社区允许更新的字段白名单
var AllowedUpdateFields = map[string]struct{}{
	"title":       {},
	"description": {},
	"rules":       {},
	"icon":        {},
	"banner":      {},
}

// NormalizeName 将社区名称规范化为小写并裁剪空白
func NormalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// ApplyNormalizedName 将社区名称规范化并写回实体
func (c *Community) ApplyNormalizedName() {
	if c == nil {
		return
	}
	c.Name = NormalizeName(c.Name)
}

// ValidateName 校验社区名称合法性
func (c *Community) ValidateName() error {
	if c == nil {
		return nil
	}
	name := NormalizeName(c.Name)
	if len(name) < NameMinLength || len(name) > NameMaxLength {
		return ErrNameLengthInvalid
	}
	if !communityNameAllowedRegexp.MatchString(name) {
		return ErrNameCharInvalid
	}
	if !communityNamePrefixRegexp.MatchString(name) {
		return ErrNamePrefixInvalid
	}
	if _, exists := reservedCommunityNames[name]; exists {
		return ErrNameReserved
	}
	return nil
}

// ValidateTitle 校验社区标题
func ValidateTitle(title string) error {
	t := strings.TrimSpace(title)
	if t == "" {
		return ErrTitleEmpty
	}
	if utf8.RuneCountInString(t) > TitleMaxLength {
		return ErrTitleTooLong
	}
	return nil
}

// ValidateDescription 校验社区描述
func ValidateDescription(description string) error {
	if utf8.RuneCountInString(description) > DescriptionMaxLength {
		return ErrDescriptionTooLong
	}
	return nil
}

// ValidateRules 校验社区规则
func ValidateRules(rules string) error {
	if utf8.RuneCountInString(rules) > RulesMaxLength {
		return ErrRulesTooLong
	}
	return nil
}

// ValidateUpdateFields 校验更新字段映射，返回清理后的映射
func ValidateUpdateFields(updates map[string]interface{}) (map[string]interface{}, error) {
	cleaned := make(map[string]interface{}, len(updates))
	for k, v := range updates {
		if _, ok := AllowedUpdateFields[k]; ok {
			cleaned[k] = v
		}
	}
	if len(cleaned) == 0 {
		return nil, ErrNoValidUpdateField
	}
	return cleaned, nil
}

// CanSubscribe 校验用户是否可订阅该社区
func (c *Community) CanSubscribe(userID uint) error {
	if c == nil {
		return nil
	}
	if c.IsPrivate && c.OwnerID != userID {
		return ErrPrivateSubscribe
	}
	return nil
}
