// Package dto 包含数据传输对象中的查询参数
// 定义标准的查询、过滤和排序参数
package dto

// PaginationQuery 分页查询参数
// 用于所有需要分页的API接口
type PaginationQuery struct {
	Page     int `form:"page,default=1"`       // 当前页码，默认为1
	PageSize int `form:"page_size,default=10"` // 每页数量，默认为10
	Offset   int `form:"-"`                    // 偏移量（内部计算，不接受外部输入）
}

// Validate 验证并标准化分页参数
func (p *PaginationQuery) Validate() {
	if p.Page < 1 {
		p.Page = 1
	}
	if p.PageSize < 1 {
		p.PageSize = 10
	} else if p.PageSize > 100 {
		p.PageSize = 100 // 限制最大页大小为100，防止过大查询
	}

	p.Offset = (p.Page - 1) * p.PageSize
}

// GetOffset 获取偏移量
func (p *PaginationQuery) GetOffset() int {
	return p.Offset
}

// GetLimit 获取限制数
func (p *PaginationQuery) GetLimit() int {
	return p.PageSize
}

// QueryParams 通用查询参数
// 包含分页、排序和搜索功能
type QueryParams struct {
	Page           int    `form:"page,default=1"`       // 当前页码
	PageSize       int    `form:"page_size,default=10"` // 每页数量
	Offset         int    `form:"-"`                    // 偏移量（内部计算）
	OrderBy        string `form:"order_by"`             // 排序字段
	OrderDirection string `form:"order_direction"`      // 排序方向 (asc/desc)
	Search         string `form:"search"`               // 搜索关键词
	TimeRange      string `form:"time_range"`           // 时间范围 (hour/day/week/month/year/all)
	Cursor         string `form:"cursor"`               // 分页游标（base64编码的结构体）
}

// Validate 验证和标准化查询参数
func (q *QueryParams) Validate() {
	if q.Page < 1 {
		q.Page = 1
	}
	if q.PageSize < 1 {
		q.PageSize = 10
	} else if q.PageSize > 100 {
		q.PageSize = 100 // 限制最大页大小
	}

	q.Offset = (q.Page - 1) * q.PageSize

	// 标准化排序方向
	if q.OrderDirection != "asc" && q.OrderDirection != "desc" {
		q.OrderDirection = "desc" // 默认降序
	}

	// 验证排序字段（白名单机制）
	allowedOrderBy := map[string]bool{
		"created_at":    true,
		"updated_at":    true,
		"score":         true,
		"view_count":    true,
		"comment_count": true,
		"upvotes":       true,
		"downvotes":     true,
		"id":            true,
	}

	if q.OrderBy != "" && !allowedOrderBy[q.OrderBy] {
		// 如果不在白名单中，重置为默认值
		// 或者设为Empty，让后续逻辑处理默认排序
		q.OrderBy = ""
	}
}

// GetOffset 获取偏移量
func (q *QueryParams) GetOffset() int {
	return q.Offset
}

// GetLimit 获取限制数
func (q *QueryParams) GetLimit() int {
	return q.PageSize
}

// GetOrderClause 获取排序子句
func (q *QueryParams) GetOrderClause() string {
	if q.OrderBy == "" {
		return ""
	}
	return q.OrderBy + " " + q.OrderDirection
}
