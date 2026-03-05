// Package user 定义用户角色相关的领域类型
package user

import "strings"

// SystemRole 系统级角色
type SystemRole string

const (
	// SystemRoleUser 普通用户角色
	SystemRoleUser SystemRole = "user" // 普通用户
	// SystemRoleAdmin 系统管理员角色
	SystemRoleAdmin SystemRole = "admin" // 管理员
)

// NormalizeSystemRole 规范化角色值，确保只返回已知角色
func NormalizeSystemRole(value string) SystemRole {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case string(SystemRoleAdmin):
		return SystemRoleAdmin
	default:
		return SystemRoleUser
	}
}

// IsAdmin 判断是否为管理员角色
func (r SystemRole) IsAdmin() bool {
	return r == SystemRoleAdmin
}

// IsAdmin 判断用户是否具备管理员权限
func (p Profile) IsAdmin() bool {
	return p.SystemRole.IsAdmin()
}
