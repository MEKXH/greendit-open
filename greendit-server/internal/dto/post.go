// Package dto 数据传输对象定义
package dto

import (
	domainpost "greendit-server/internal/domain/post"
	domaintag "greendit-server/internal/domain/tag"
	"greendit-server/internal/models"
	"time"

	json "github.com/bytedance/sonic"
)

// ContentBlockRequest 内容块请求结构体
type ContentBlockRequest struct {
	Type     domainpost.ContentBlockType `json:"type" binding:"required,oneof=text image video link poll" example:"text"` // 内容块类型（必填）
	Order    int                         `json:"order" example:"0"`                                                       // 排序顺序（可选，服务端会自动处理）
	Content  string                      `json:"content,omitempty" binding:"max=2000" example:"This is the post content"` // 文本内容（最大2000字符）
	URL      string                      `json:"url,omitempty" binding:"omitempty,url,max=1000" example:"https://..."`    // 资源URL（最大1000字符）
	Title    string                      `json:"title,omitempty" binding:"max=300" example:"Section Title"`               // 标题（最大300字符）
	Metadata map[string]interface{}      `json:"metadata,omitempty"`                                                      // JSON格式的扩展数据
}

// CreatePostRequest 创建帖子请求结构体
// 定义创建Post时需要提供的数据和验证Rules
type CreatePostRequest struct {
	Title         string                `json:"title" binding:"required,min=1,max=300" example:"My first post"` // 帖子标题（必填，1-300字符）
	Summary       string                `json:"summary,omitempty" binding:"max=500" example:"A brief summary"`  // 帖子摘要（可选，最大500字符）
	ContentBlocks []ContentBlockRequest `json:"content_blocks" binding:"required,min=1,max=20"`                 // 内容块列表（必填，至少1个，最多20个）
	Tags          []string              `json:"tags,omitempty" binding:"max=10"`                                // 标签列表（可选，最多10个标签，每个标签最大50字符）
	CommunityID   uint                  `json:"community_id" binding:"required" example:"1"`                    // 所属子论坛ID（必填）
}

// UpdatePostRequest 更新帖子请求结构体
// 定义更新Post时可以修改的字段
type UpdatePostRequest struct {
	Title         string                `json:"title,omitempty" binding:"max=300" example:"Updated title"`     // 帖子标题（可选，最大300字符）
	Summary       string                `json:"summary,omitempty" binding:"max=500" example:"Updated summary"` // 帖子摘要（可选，最大500字符）
	ContentBlocks []ContentBlockRequest `json:"content_blocks,omitempty" binding:"max=20"`                     // 内容块列表（可选，最多20个）
	Tags          []string              `json:"tags,omitempty" binding:"max=10"`                               // 标签列表（可选，最多10个标签）
}

// TagDTO 标签信息
type TagDTO struct {
	ID          uint   `json:"id"`                    // 标签ID
	Name        string `json:"name"`                  // 标签名称
	Color       string `json:"color,omitempty"`       // 标签颜色
	Description string `json:"description,omitempty"` // 标签描述
	UsageCount  int    `json:"usage_count"`           // 使用次数
}

// ContentBlockDTO 内容块信息
type ContentBlockDTO struct {
	ID       uint                        `json:"id"`                 // 内容块ID
	Type     domainpost.ContentBlockType `json:"type"`               // 内容块类型
	Order    int                         `json:"order"`              // 排序顺序
	Content  string                      `json:"content,omitempty"`  // 文本内容
	URL      string                      `json:"url,omitempty"`      // 资源链接
	Title    string                      `json:"title,omitempty"`    // 标题
	Metadata map[string]interface{}      `json:"metadata,omitempty"` // 扩展元数据
}

// PostDetailDTO 帖子详情DTO
type PostDetailDTO struct {
	ID           uint                  `json:"id"`                // 帖子ID
	Title        string                `json:"title"`             // 帖子标题
	Summary      string                `json:"summary,omitempty"` // 帖子摘要
	Score        int                   `json:"score"`             // 得分
	ViewCount    int                   `json:"view_count"`        // 查看次数
	CommentCount int                   `json:"comment_count"`     // 评论数量
	Upvotes      int                   `json:"upvotes"`           // 点赞数
	Downvotes    int                   `json:"downvotes"`         // 点踩数
	Status       domainpost.PostStatus `json:"status"`            // 帖子状态
	IsPinned     bool                  `json:"is_pinned"`         // 是否置顶
	IsLocked     bool                  `json:"is_locked"`         // 是否锁定
	IsSaved      bool                  `json:"is_saved"`          // 是否收藏
	UserVote     int                   `json:"user_vote"`         // 当前用户投票状态
	UserID       uint                  `json:"user_id"`           // 作者ID
	CommunityID  uint                  `json:"community_id"`      // 社区ID
	CreatedAt    time.Time             `json:"created_at"`        // 创建时间
	UpdatedAt    time.Time             `json:"updated_at"`        // 更新时间

	// 关联信息
	User          *UserSummaryDTO      `json:"user,omitempty"`           // 作者信息
	Community     *CommunitySummaryDTO `json:"community,omitempty"`      // 社区信息
	ContentBlocks []ContentBlockDTO    `json:"content_blocks,omitempty"` // 内容块列表
	Tags          []TagDTO             `json:"tags,omitempty"`           // 标签列表
}

// PostListItemDTO 帖子列表项DTO
type PostListItemDTO struct {
	ID           uint                  `json:"id"`                  // 帖子ID
	Title        string                `json:"title"`               // 帖子标题
	Summary      string                `json:"summary,omitempty"`   // 帖子摘要
	Score        int                   `json:"score"`               // 得分
	ViewCount    int                   `json:"view_count"`          // 查看次数
	CommentCount int                   `json:"comment_count"`       // 评论数量
	Status       domainpost.PostStatus `json:"status"`              // 帖子状态
	IsPinned     bool                  `json:"is_pinned"`           // 是否置顶
	IsSaved      *bool                 `json:"is_saved"`            // 使用指针类型，未登录时为null，已登录时返回true/false
	UserVote     *int                  `json:"user_vote,omitempty"` // 用户投票状态：null=未登录，1=点赞，-1=点踩，0=已登录但未投票
	UserID       uint                  `json:"user_id"`             // 作者ID
	CommunityID  uint                  `json:"community_id"`        // 社区ID
	CreatedAt    time.Time             `json:"created_at"`          // 创建时间

	// 关联信息（更精简）
	User      *UserMinimalDTO      `json:"user,omitempty"`      // 作者信息
	Community *CommunityMinimalDTO `json:"community,omitempty"` // 社区信息

	// 分页游标
	Cursor     string `json:"cursor,omitempty"`      // 当前项的游标
	NextCursor string `json:"next_cursor,omitempty"` // 下一页的游标（仅在响应列表的最后一项或元数据中返回）
}

// PaginatedListResultPostListItemDTO 分页列表结果包装器
// 用于Swagger文档生成，解决泛型支持问题
type PaginatedListResultPostListItemDTO struct {
	Data       []PostListItemDTO `json:"data"`
	NextCursor string            `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// ToContentBlockDTO 将内容Block模型转换为内容BlockDTO
func ToContentBlockDTO(block *models.ContentBlock) ContentBlockDTO {
	// 将 datatypes.JSON 转换为 map[string]interface{}
	var metadata map[string]interface{}
	if block.Metadata != nil {
		// datatypes.JSON 是 []byte 类型，需要反序列化
		if err := json.Unmarshal(block.Metadata, &metadata); err != nil {
			// 如果解析失败，使用Emptymap
			metadata = make(map[string]interface{})
		}
	}

	return ContentBlockDTO{
		ID:       block.ID,
		Type:     domainpost.ContentBlockType(block.Type),
		Order:    block.Order,
		Content:  block.Content,
		URL:      block.URL,
		Title:    block.Title,
		Metadata: metadata,
	}
}

// ToContentBlockDTOs 将内容Block数组转换为内容BlockDTO数组
func ToContentBlockDTOs(blocks []*models.ContentBlock) []ContentBlockDTO {
	if len(blocks) == 0 {
		return []ContentBlockDTO{}
	}

	result := make([]ContentBlockDTO, len(blocks))
	for i, block := range blocks {
		result[i] = ToContentBlockDTO(block)
	}
	return result
}

// ToPostDetailDTO 将Post模型转换为PostDetailDTO
func ToPostDetailDTO(post *models.Post, userVote int) *PostDetailDTO {
	if post == nil {
		return nil
	}

	return &PostDetailDTO{
		ID:           post.ID,
		Title:        post.Title,
		Summary:      post.Summary,
		Score:        post.Score,
		ViewCount:    post.ViewCount,
		CommentCount: post.CommentCount,
		Upvotes:      post.Upvotes,
		Downvotes:    post.Downvotes,
		Status:       domainpost.PostStatus(post.Status),
		IsPinned:     post.IsPinned,
		IsLocked:     post.IsLocked,
		IsSaved:      false, // 默认为false，需要单独设置
		UserVote:     userVote,
		UserID:       post.UserID,
		CommunityID:  post.CommunityID,
		CreatedAt:    post.CreatedAt,
		UpdatedAt:    post.UpdatedAt,

		User:          ToUserSummaryDTO(post.User),
		Community:     ToCommunitySummaryDTO(post.Community),
		ContentBlocks: ToContentBlockDTOs(post.ContentBlocks),
	}
}

// ToPostDetailDTOWithSaved 将Post模型转换为PostDetailDTO（包含收藏状态）
func ToPostDetailDTOWithSaved(post *models.Post, isSaved bool, userVote int) *PostDetailDTO {
	if post == nil {
		return nil
	}

	dto := ToPostDetailDTO(post, userVote)
	dto.IsSaved = isSaved
	return dto
}

// ToPostListItemDTO 将Post模型转换为PostListItemDTO
func ToPostListItemDTO(post *models.Post) *PostListItemDTO {
	if post == nil {
		return nil
	}

	return &PostListItemDTO{
		ID:           post.ID,
		Title:        post.Title,
		Summary:      post.Summary,
		Score:        post.Score,
		ViewCount:    post.ViewCount,
		CommentCount: post.CommentCount,
		Status:       domainpost.PostStatus(post.Status),
		IsPinned:     post.IsPinned,
		IsSaved:      nil, // 未登录用户时为null，需要单独设置
		UserVote:     nil, // 未登录用户时为null，需要单独设置
		UserID:       post.UserID,
		CommunityID:  post.CommunityID,
		CreatedAt:    post.CreatedAt,

		User:      ToUserMinimalDTO(post.User),
		Community: ToCommunityMinimalDTO(post.Community),
	}
}

// ToPostListItemDTOWithSaved 将Post模型转换为PostListItemDTO（包含收藏状态）
func ToPostListItemDTOWithSaved(post *models.Post, isSaved bool) *PostListItemDTO {
	if post == nil {
		return nil
	}

	dto := ToPostListItemDTO(post)
	dto.IsSaved = &isSaved // 设置为指针类型，表示已登录用户的收藏状态
	return dto
}

// ToPostListItemDTOs 将Post数组转换为PostListItemDTO数组
func ToPostListItemDTOs(posts []models.Post) []PostListItemDTO {
	if len(posts) == 0 {
		return []PostListItemDTO{}
	}

	result := make([]PostListItemDTO, len(posts))
	for i := range posts {
		result[i] = *ToPostListItemDTO(&posts[i])
	}
	return result
}

// ToPostListItemDTOsWithSaved 将Post数组转换为PostListItemDTO数组（包含收藏状态）
func ToPostListItemDTOsWithSaved(posts []models.Post, savedStatus map[uint]bool) []PostListItemDTO {
	if len(posts) == 0 {
		return []PostListItemDTO{}
	}

	result := make([]PostListItemDTO, len(posts))
	for i := range posts {
		isSaved := savedStatus[posts[i].ID] // 如果map中没有，默认为false
		dto := ToPostListItemDTOWithSaved(&posts[i], isSaved)
		result[i] = *dto
	}
	return result
}

// ToPostListItemDTOsWithVoteAndSaved 将Post数组转换为PostListItemDTO数组（包含收藏状态和投票状态）
func ToPostListItemDTOsWithVoteAndSaved(posts []models.Post, savedStatus map[uint]bool, voteStatus map[uint]int) []PostListItemDTO {
	if len(posts) == 0 {
		return []PostListItemDTO{}
	}

	result := make([]PostListItemDTO, len(posts))
	for i := range posts {
		isSaved := savedStatus[posts[i].ID] // 如果map中没有，默认为false
		userVote := voteStatus[posts[i].ID] // 如果map中没有，默认为0

		dto := ToPostListItemDTO(&posts[i])
		dto.IsSaved = &isSaved
		dto.UserVote = &userVote
		result[i] = *dto
	}
	return result
}

// ToPostListItemDTOsForAnonymous 将Post数组转换为PostListItemDTO数组（未登录用户）
func ToPostListItemDTOsForAnonymous(posts []models.Post) []PostListItemDTO {
	if len(posts) == 0 {
		return []PostListItemDTO{}
	}

	result := make([]PostListItemDTO, len(posts))
	for i := range posts {
		result[i] = *ToPostListItemDTO(&posts[i])
		// IsSaved 和 UserVote 保持为 nil，未登录用户
	}
	return result
}

// ToPostListItemDTOWithVote 将Post模型转换为PostListItemDTO（包含投票状态）
func ToPostListItemDTOWithVote(post *models.Post, userVote *int) *PostListItemDTO {
	if post == nil {
		return nil
	}

	dto := ToPostListItemDTO(post)
	dto.UserVote = userVote // 设置投票状态
	return dto
}

// ToPostListItemDTOsWithVote 将Post数组转换为PostListItemDTO数组（包含投票状态）
func ToPostListItemDTOsWithVote(posts []models.Post, voteStatus map[uint]int) []PostListItemDTO {
	if len(posts) == 0 {
		return []PostListItemDTO{}
	}

	result := make([]PostListItemDTO, len(posts))
	for i := range posts {
		userVote := voteStatus[posts[i].ID] // 如果map中没有，默认为0
		dto := ToPostListItemDTOWithVote(&posts[i], &userVote)
		result[i] = *dto
	}
	return result
}

// =================== 领域模型转换函数 ===================

// toPostUserMinimalDTOFromDomain 将领域层用户极简模型转换为 UserMinimalDTO
func toPostUserMinimalDTOFromDomain(user *domainpost.UserMinimal) *UserMinimalDTO {
	if user == nil {
		return nil
	}
	return &UserMinimalDTO{
		ID:       user.ID,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

// toPostCommunityMinimalDTOFromDomain 将领域层社区极简模型转换为 CommunityMinimalDTO
func toPostCommunityMinimalDTOFromDomain(community *domainpost.CommunityMinimal) *CommunityMinimalDTO {
	if community == nil {
		return nil
	}
	return &CommunityMinimalDTO{
		ID:   community.ID,
		Name: community.Name,
		Icon: community.Icon,
	}
}

// ToPostListItemDTOFromDomain 将领域Post列表项转换为PostListItemDTO
func ToPostListItemDTOFromDomain(post domainpost.ListItem) PostListItemDTO {
	return PostListItemDTO{
		ID:           post.ID,
		Title:        post.Title,
		Summary:      post.Summary,
		Score:        post.Score,
		ViewCount:    post.ViewCount,
		CommentCount: post.CommentCount,
		Status:       domainpost.PostStatus(post.Status),
		IsPinned:     post.IsPinned,
		IsSaved:      post.IsSaved,
		UserVote:     post.UserVote,
		UserID:       post.UserID,
		CommunityID:  post.CommunityID,
		CreatedAt:    post.CreatedAt,
		User:         toPostUserMinimalDTOFromDomain(post.User),
		Community:    toPostCommunityMinimalDTOFromDomain(post.Community),
		Cursor:       post.Cursor,
		NextCursor:   post.NextCursor,
	}
}

// toPostUserSummaryDTOFromDomain 将领域层用户摘要模型转换为 UserSummaryDTO
func toPostUserSummaryDTOFromDomain(user *domainpost.UserSummary) *UserSummaryDTO {
	if user == nil {
		return nil
	}
	return &UserSummaryDTO{
		ID:         user.ID,
		Username:   user.Username,
		Avatar:     user.Avatar,
		Karma:      user.Karma,
		IsVerified: user.IsVerified,
	}
}

// toPostCommunitySummaryDTOFromDomain 将领域层社区摘要模型转换为 CommunitySummaryDTO
func toPostCommunitySummaryDTOFromDomain(community *domainpost.CommunitySummary) *CommunitySummaryDTO {
	if community == nil {
		return nil
	}
	return &CommunitySummaryDTO{
		ID:          community.ID,
		Name:        community.Name,
		Title:       community.Title,
		Description: community.Description,
		Icon:        community.Icon,
		Subscribers: community.Subscribers,
		IsPrivate:   community.IsPrivate,
	}
}

// toPostContentBlockDTOFromDomain 将领域层内容块转换为 内容BlockDTO
func toPostContentBlockDTOFromDomain(block domainpost.ContentBlock) ContentBlockDTO {
	return ContentBlockDTO{
		ID:       block.ID,
		Type:     block.Type,
		Order:    block.Order,
		Content:  block.Content,
		URL:      block.URL,
		Title:    block.Title,
		Metadata: block.Metadata,
	}
}

// toPostContentBlockDTOsFromDomain 批量将领域层内容块转换为 内容BlockDTO 数组
func toPostContentBlockDTOsFromDomain(blocks []domainpost.ContentBlock) []ContentBlockDTO {
	if len(blocks) == 0 {
		return []ContentBlockDTO{}
	}
	result := make([]ContentBlockDTO, len(blocks))
	for i, block := range blocks {
		result[i] = toPostContentBlockDTOFromDomain(block)
	}
	return result
}

// toPostTagDTOFromDomain 将领域层标签转换为 TagDTO
func toPostTagDTOFromDomain(tag domainpost.Tag) TagDTO {
	return TagDTO{
		ID:          tag.ID,
		Name:        tag.Name,
		Color:       tag.Color,
		Description: tag.Description,
		UsageCount:  tag.UsageCount,
	}
}

// toPostTagDTOsFromDomain 批量将领域层标签转换为 TagDTO 数组
func toPostTagDTOsFromDomain(tags []domainpost.Tag) []TagDTO {
	if len(tags) == 0 {
		return []TagDTO{}
	}
	result := make([]TagDTO, len(tags))
	for i, tag := range tags {
		result[i] = toPostTagDTOFromDomain(tag)
	}
	return result
}

// ToPostDetailDTOFromDomain 将领域Post详情转换为PostDetailDTO
func ToPostDetailDTOFromDomain(detail *domainpost.Detail) *PostDetailDTO {
	if detail == nil {
		return nil
	}

	return &PostDetailDTO{
		ID:            detail.ID,
		Title:         detail.Title,
		Summary:       detail.Summary,
		Score:         detail.Score,
		ViewCount:     detail.ViewCount,
		CommentCount:  detail.CommentCount,
		Upvotes:       detail.Upvotes,
		Downvotes:     detail.Downvotes,
		Status:        detail.Status,
		IsPinned:      detail.IsPinned,
		IsLocked:      detail.IsLocked,
		IsSaved:       detail.IsSaved,
		UserVote:      detail.UserVote,
		UserID:        detail.UserID,
		CommunityID:   detail.CommunityID,
		CreatedAt:     detail.CreatedAt,
		UpdatedAt:     detail.UpdatedAt,
		User:          toPostUserSummaryDTOFromDomain(detail.User),
		Community:     toPostCommunitySummaryDTOFromDomain(detail.Community),
		ContentBlocks: toPostContentBlockDTOsFromDomain(detail.ContentBlocks),
		Tags:          toPostTagDTOsFromDomain(detail.Tags),
	}
}

// ToPostListItemDTOsFromDomain 将领域Post列表转换为PostListItemDTO数组
func ToPostListItemDTOsFromDomain(posts []domainpost.ListItem) []PostListItemDTO {
	if len(posts) == 0 {
		return []PostListItemDTO{}
	}
	result := make([]PostListItemDTO, len(posts))
	for i, post := range posts {
		result[i] = ToPostListItemDTOFromDomain(post)
	}
	return result
}

// =================== 标签转换函数 ===================

// ToTagDTO 将Tag模型转换为TagDTO
func ToTagDTO(tag *models.Tag) TagDTO {
	if tag == nil {
		return TagDTO{}
	}
	return TagDTO{
		ID:          tag.ID,
		Name:        tag.Name,
		Color:       tag.Color,
		Description: tag.Description,
		UsageCount:  tag.UsageCount,
	}
}

// ToTagDTOs 将Tag数组转换为TagDTO数组
func ToTagDTOs(tags []*models.Tag) []TagDTO {
	if len(tags) == 0 {
		return []TagDTO{}
	}

	result := make([]TagDTO, len(tags))
	for i, tag := range tags {
		result[i] = ToTagDTO(tag)
	}
	return result
}

// ToTagDTOFromDomain 将领域Tag转换为TagDTO
func ToTagDTOFromDomain(tag *domaintag.Tag) TagDTO {
	if tag == nil {
		return TagDTO{}
	}
	return TagDTO{
		ID:          tag.ID,
		Name:        tag.Name,
		Color:       tag.Color,
		Description: tag.Description,
		UsageCount:  tag.UsageCount,
	}
}

// ToTagDTOsFromDomain 将领域Tag数组转换为TagDTO数组
func ToTagDTOsFromDomain(tags []*domaintag.Tag) []TagDTO {
	if len(tags) == 0 {
		return []TagDTO{}
	}

	result := make([]TagDTO, len(tags))
	for i, tag := range tags {
		result[i] = ToTagDTOFromDomain(tag)
	}
	return result
}

// ToPostDetailDTOWithTags 将Post模型转换为PostDetailDTO（包含标签）
func ToPostDetailDTOWithTags(post *models.Post, userVote int) *PostDetailDTO {
	if post == nil {
		return nil
	}

	dto := ToPostDetailDTO(post, userVote)
	dto.Tags = ToTagDTOs(post.Tags)
	return dto
}
