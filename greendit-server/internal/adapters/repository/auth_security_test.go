package repository

import (
	"testing"

	"greendit-server/internal/infra/cache"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// MockCacheService for testing
type MockCacheService struct {
	cache.CacheService
}

func TestAuthRepository_Security_TimingAttackMitigation_Init(t *testing.T) {
	// Arrange
	db := &gorm.DB{}

	// Act
	repo := NewAuthRepository(db, nil)
	authRepo, ok := repo.(*authRepository)

	// Assert
	assert.True(t, ok, "Repository should be of type *authRepository")
	assert.NotEmpty(t, authRepo.dummyHash, "dummyHash should be initialized")

	// 验证哈希是有效的 bcrypt 哈希
	cost, err := bcrypt.Cost(authRepo.dummyHash)
	assert.NoError(t, err, "dummyHash should be a valid bcrypt hash")
	assert.Equal(t, bcrypt.DefaultCost, cost, "dummyHash should use default cost")
}
