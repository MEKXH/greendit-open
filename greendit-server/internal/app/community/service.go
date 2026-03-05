// Package community 提供社区相关的应用层服务（当前为仓储适配器的薄封装）
package community

import (
	"context"
	"strings"
	"time"

	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/errx"
	"greendit-server/internal/ports"
)

// service 是社区模块的应用层服务实现
type service struct {
	repo      ports.CommunityRepository
	userRepo  ports.UserRepository
	domainSvc *domaincommunity.DomainService
}

// NewService 创建新的社区应用层服务
func NewService(repo ports.CommunityRepository, userRepo ports.UserRepository) Service {
	return &service{
		repo:      repo,
		userRepo:  userRepo,
		domainSvc: domaincommunity.NewDomainService(),
	}
}

// normalizeCommunitySearch 规范化社区搜索关键词，去除首尾空白
func normalizeCommunitySearch(query string) string {
	return strings.TrimSpace(query)
}

// CreateCommunity 创建社区规范化名称 → 校验输入 → 检查重名 → 持久化
func (s *service) CreateCommunity(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
	input.Name = domaincommunity.NormalizeName(input.Name)
	if err := validateCreateInput(input); err != nil {
		return 0, err
	}

	if _, err := s.repo.GetCommunityByName(ctx, input.Name); err == nil {
		return 0, errx.NewDuplicateError("社区名称已存在")
	} else if err != nil && !errx.IsNotFound(err) {
		return 0, err
	}

	return s.repo.CreateCommunity(ctx, input)
}

// GetCommunityByName 根据社区名称获取社区详情
func (s *service) GetCommunityByName(ctx context.Context, name string) (*domaincommunity.Community, error) {
	cleanName := domaincommunity.NormalizeName(name)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return nil, errx.NewValidationError(err.Error())
	}
	return s.repo.GetCommunityByName(ctx, cleanName)
}

// GetCommunityByID 根据社区 ID 获取社区详情
func (s *service) GetCommunityByID(ctx context.Context, id uint) (*domaincommunity.Community, error) {
	return s.repo.GetCommunityByID(ctx, id)
}

// GetCommunities 获取社区列表
func (s *service) GetCommunities(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error) {
	return s.repo.GetCommunities(ctx, page, limit, userID)
}

// GetCommunitiesWithQuery 带排序、搜索条件获取社区列表
func (s *service) GetCommunitiesWithQuery(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error) {
	cleanSearch := normalizeCommunitySearch(search)
	return s.repo.GetCommunitiesWithQuery(ctx, page, limit, orderBy, orderDirection, cleanSearch, userID)
}

// GetAllCommunities 获取所有社区列表
func (s *service) GetAllCommunities(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error) {
	return s.repo.GetAllCommunities(ctx, page, limit)
}

// UpdateCommunity 更新社区信息，校验输入后委派仓储层持久化
func (s *service) UpdateCommunity(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error {
	cleanUpdates, err := validateUpdateInput(updates)
	if err != nil {
		return err
	}
	return s.repo.UpdateCommunity(ctx, communityID, userID, cleanUpdates)
}

// DeleteCommunity 删除社区
func (s *service) DeleteCommunity(ctx context.Context, communityID uint, userID uint) error {
	return s.repo.DeleteCommunity(ctx, communityID, userID)
}

// GetCommunityPosts 获取社区内的帖子列表
func (s *service) GetCommunityPosts(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return s.repo.GetCommunityPosts(ctx, communityID, sortBy, page, limit)
}

// GetCommunityPostsWithQuery 带排序、搜索条件获取社区内帖子列表
func (s *service) GetCommunityPostsWithQuery(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error) {
	cleanSearch := normalizeCommunitySearch(search)
	return s.repo.GetCommunityPostsWithQuery(ctx, communityID, sortBy, orderBy, orderDirection, cleanSearch, page, limit)
}

// SubscribeCommunity 订阅社区规范化名称 → 校验 → 获取社区与用户 → 领域服务校验 → 持久化
func (s *service) SubscribeCommunity(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
	cleanName := domaincommunity.NormalizeName(communityName)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return errx.NewValidationError(err.Error())
	}

	// 1. 获取社区领域对象
	community, err := s.repo.GetCommunityByName(ctx, cleanName)
	if err != nil {
		return err
	}

	// 2. 获取用户领域对象 (Profile 包含 Karma)
	profile, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	// 3. 使用领域服务进行跨聚合校验
	// 需要将 domainuser.Profile 适配为 DomainService 期望的 User 实体（或调整 DomainService 接收 Profile）
	// 目前 DomainService 接收 *Community 和 *domainuser.User，我们需要确保类型匹配
	// 为了简化，我们直接在应用层转换或调整领域服务
	userEntity := &domainuser.User{
		ID:    profile.ID,
		Karma: profile.Karma,
	}

	if err := s.domainSvc.ValidateSubscription(community, userEntity); err != nil {
		return errx.NewValidationError(err.Error())
	}

	return s.repo.SubscribeCommunity(ctx, userID, cleanName, notificationEnabled)
}

// UnsubscribeCommunity 取消订阅社区
func (s *service) UnsubscribeCommunity(ctx context.Context, userID uint, communityName string) error {
	cleanName := domaincommunity.NormalizeName(communityName)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return err
	}
	return s.repo.UnsubscribeCommunity(ctx, userID, cleanName)
}

// IsSubscribed 检查用户是否已订阅指定社区
func (s *service) IsSubscribed(ctx context.Context, userID uint, communityName string) (bool, error) {
	cleanName := domaincommunity.NormalizeName(communityName)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return false, err
	}
	return s.repo.IsSubscribed(ctx, userID, cleanName)
}

// GetSubscribers 获取社区订阅者列表
func (s *service) GetSubscribers(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error) {
	cleanName := domaincommunity.NormalizeName(communityName)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return nil, 0, err
	}
	return s.repo.GetSubscribers(ctx, cleanName, page, limit)
}

// GetSubscribersWithQuery 带排序、搜索条件获取社区订阅者列表
func (s *service) GetSubscribersWithQuery(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error) {
	cleanName := domaincommunity.NormalizeName(communityName)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return nil, 0, err
	}
	cleanSearch := normalizeCommunitySearch(search)
	return s.repo.GetSubscribersWithQuery(ctx, cleanName, page, limit, orderBy, orderDirection, cleanSearch)
}

// GetUserSubscriptions 获取用户订阅的社区列表
func (s *service) GetUserSubscriptions(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error) {
	return s.repo.GetUserSubscriptions(ctx, userID, page, limit)
}

// UpdateSubscriptionSettings 更新订阅设置
func (s *service) UpdateSubscriptionSettings(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error {
	cleanName := domaincommunity.NormalizeName(communityName)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return err
	}
	return s.repo.UpdateSubscriptionSettings(ctx, userID, cleanName, notificationEnabled, muteUntil)
}

// GetSubscriptionStats 获取社区订阅统计
func (s *service) GetSubscriptionStats(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error) {
	cleanName := domaincommunity.NormalizeName(communityName)
	if err := (&domaincommunity.Community{Name: cleanName}).ValidateName(); err != nil {
		return nil, err
	}
	return s.repo.GetSubscriptionStats(ctx, cleanName)
}

// UpdateSubscriptionCounts 更新社区订阅计数
func (s *service) UpdateSubscriptionCounts(ctx context.Context, communityID uint) error {
	return s.repo.UpdateSubscriptionCounts(ctx, communityID)
}
