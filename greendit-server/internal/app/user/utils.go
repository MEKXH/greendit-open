// Package user 提供用户相关的应用层服务与用例实现
// 包含User资料管理、关注关系、收藏Post等功能
package user

// ValidateOrderBy 验证排序字段是否在允许列表中
// 如果字段有效返回该字段，否则返回Empty字符串
func ValidateOrderBy(orderBy string, allowedFields map[string]bool) string {
	if allowedFields[orderBy] {
		return orderBy
	}
	return ""
}
