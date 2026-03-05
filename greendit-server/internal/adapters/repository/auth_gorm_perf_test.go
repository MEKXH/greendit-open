package repository

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"testing"
	"time"

	"greendit-server/internal/infra/auth"
	"greendit-server/internal/models"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type authPerfUserRow struct {
	ID       uint   `gorm:"primaryKey"`
	Username string `gorm:"uniqueIndex;not null"`
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
}

func (authPerfUserRow) TableName() string { return "users" }

type authPerfRefreshTokenRow struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"not null;index"`
	TokenHash  string    `gorm:"uniqueIndex;not null;size:512"`
	ExpiresAt  time.Time `gorm:"not null;index"`
	IsRevoked  bool      `gorm:"default:false;index"`
	UseCount   int       `gorm:"default:0"`
	LastUsedAt *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}

func (authPerfRefreshTokenRow) TableName() string { return "refresh_tokens" }

type refreshTokenSQLCounter struct {
	gormlogger.Interface
	mu                 sync.Mutex
	refreshTokenDelete int
}

func newRefreshTokenSQLCounter() *refreshTokenSQLCounter {
	base := gormlogger.New(
		log.New(io.Discard, "", 0),
		gormlogger.Config{SlowThreshold: time.Second, LogLevel: gormlogger.Silent, Colorful: false},
	)
	return &refreshTokenSQLCounter{Interface: base}
}

func (l *refreshTokenSQLCounter) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	l.Interface = l.Interface.LogMode(level)
	return l
}

func (l *refreshTokenSQLCounter) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	sql, _ := fc()
	normalized := strings.ToLower(strings.TrimSpace(sql))
	if strings.HasPrefix(normalized, "delete from") && strings.Contains(normalized, "refresh_tokens") {
		l.mu.Lock()
		l.refreshTokenDelete++
		l.mu.Unlock()
	}
	l.Interface.Trace(ctx, begin, fc, err)
}

func (l *refreshTokenSQLCounter) deleteCount() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.refreshTokenDelete
}

func openAuthPerfTestDB(t *testing.T) (*gorm.DB, *refreshTokenSQLCounter) {
	t.Helper()
	sqlCounter := newRefreshTokenSQLCounter()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: sqlCounter,
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&authPerfUserRow{}, &authPerfRefreshTokenRow{}))
	return db, sqlCounter
}

func createAuthPerfTestUser(t *testing.T, db *gorm.DB, suffix string) uint {
	t.Helper()
	user := &authPerfUserRow{
		Username: "perf_user_" + suffix,
		Email:    "perf_user_" + suffix + "@example.com",
		Password: "hashed_password",
	}
	require.NoError(t, db.Create(user).Error)
	return user.ID
}

func TestStoreRefreshToken_DoesNotDeleteExpiredTokensInline(t *testing.T) {
	db, sqlCounter := openAuthPerfTestDB(t)
	repo := NewAuthRepository(db, nil).(*authRepository)

	userID := createAuthPerfTestUser(t, db, "inline_cleanup")
	expiredRecord := &models.RefreshToken{
		UserID:    userID,
		TokenHash: auth.HashToken("expired-token"),
		ExpiresAt: time.Now().Add(-time.Hour),
	}
	require.NoError(t, db.Create(expiredRecord).Error)

	beforeDeleteCount := sqlCounter.deleteCount()

	err := repo.StoreRefreshToken(context.Background(), userID, "fresh-token", time.Now().Add(24*time.Hour))
	require.NoError(t, err)

	afterDeleteCount := sqlCounter.deleteCount()
	require.Equal(t, beforeDeleteCount, afterDeleteCount, "storing token should not perform inline cleanup delete")

	var stored int64
	require.NoError(t, db.Model(&models.RefreshToken{}).Where("user_id = ?", userID).Count(&stored).Error)
	require.Equal(t, int64(2), stored, "expired token should remain until background cleanup runs")
}
