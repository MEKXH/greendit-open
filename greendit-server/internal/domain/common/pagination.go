// Package common 定义通用领域类型
package common

// PaginatedListResult 通用分页结果
type PaginatedListResult[T any] struct {
	Data       []T    // 数据列表
	NextCursor string // 下一页游标
	HasMore    bool   // 是否还有更多数据
}

// PaginatedQueryResult 通用分页查询结果
type PaginatedQueryResult[T any] struct {
	Data       []T    // 数据列表
	Total      int64  // 总记录数
	NextCursor string // 下一页游标
}
