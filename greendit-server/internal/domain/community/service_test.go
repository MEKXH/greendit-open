package community

import (
	"testing"

	domainuser "greendit-server/internal/domain/user"

	"github.com/stretchr/testify/assert"
)

func TestDomainServiceValidateSubscription(t *testing.T) {
	svc := NewDomainService()

	assert.NoError(t, svc.ValidateSubscription(nil, nil))

	c := &Community{
		IsPrivate:       false,
		IsArchived:      false,
		RequireApproval: false,
		OwnerID:         1,
	}
	u := &domainuser.User{ID: 2, Karma: 10}
	assert.NoError(t, svc.ValidateSubscription(c, u))

	privateC := &Community{IsPrivate: true, OwnerID: 1}
	err := svc.ValidateSubscription(privateC, &domainuser.User{ID: 2})
	assert.ErrorIs(t, err, ErrPrivateSubscribe)

	archived := &Community{IsArchived: true}
	err = svc.ValidateSubscription(archived, &domainuser.User{ID: 1})
	assert.EqualError(t, err, "归档社区无法订阅")

	requireApproval := &Community{RequireApproval: true}
	err = svc.ValidateSubscription(requireApproval, &domainuser.User{ID: 1, Karma: -1})
	assert.EqualError(t, err, "Karma 值为负的用户无法申请加入该社区")
}
