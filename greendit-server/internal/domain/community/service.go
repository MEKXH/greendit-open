// Package community 定义社区领域服务，处理跨聚合的业务规则
package community

import (
	"errors"
	domainuser "greendit-server/internal/domain/user"
)

// DomainService 社区领域服务，处理跨聚合逻辑
type DomainService struct{}

// NewDomainService 创建社区领域服务
func NewDomainService() *DomainService {
	return &DomainService{}
}

// ValidateSubscription 校验用户是否可以订阅该社区（跨聚合逻辑）
func (s *DomainService) ValidateSubscription(c *Community, u *domainuser.User) error {
	if c == nil || u == nil {
		return nil
	}

	// 1. 基础权限校验
	if err := c.CanSubscribe(u.ID); err != nil {
		return err
	}

	// 2. 社区状态校验
	if c.IsArchived {
		return errors.New("归档社区无法订阅")
	}

	// 3. 用户 Karma 校验 (示例逻辑)
	if c.RequireApproval && u.Karma < 0 {
		return errors.New("Karma 值为负的用户无法申请加入该社区")
	}

	return nil
}
