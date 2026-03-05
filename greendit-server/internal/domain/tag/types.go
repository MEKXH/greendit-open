// Package tag 定义标签相关的领域类型
package tag

import "time"

// Tag 标签领域实体
type Tag struct {
	ID          uint      // 标签ID
	Name        string    // 标签名称（唯一标识）
	Color       string    // 标签颜色（用于显示）
	Description string    // 标签描述
	UsageCount  int       // 使用次数
	CreatedAt   time.Time // 创建时间
	UpdatedAt   time.Time // 更新时间
}
