package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"greendit-server/internal/errx"
	"greendit-server/internal/models"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type followCounterUserRow struct {
	ID             uint   `gorm:"primaryKey"`
	Username       string `gorm:"uniqueIndex;not null"`
	Email          string `gorm:"uniqueIndex;not null"`
	Password       string `gorm:"not null"`
	FollowersCount int    `gorm:"default:0"`
	FollowingCount int    `gorm:"default:0"`
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt `gorm:"index"`
}

func (followCounterUserRow) TableName() string { return "users" }

type followCounterRow struct {
	ID          uint `gorm:"primaryKey"`
	FollowerID  uint `gorm:"not null;uniqueIndex:idx_follow_pair"`
	FollowingID uint `gorm:"not null;uniqueIndex:idx_follow_pair"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

func (followCounterRow) TableName() string { return "follows" }

func openUserCounterTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&followCounterUserRow{}, &followCounterRow{}))
	return db
}

func createUserForFollowCounterTest(t *testing.T, db *gorm.DB, suffix string) uint {
	t.Helper()
	u := &followCounterUserRow{
		Username: "follow_counter_" + suffix,
		Email:    "follow_counter_" + suffix + "@example.com",
		Password: "hashed_password",
	}
	require.NoError(t, db.Create(u).Error)
	return u.ID
}

func assertFollowCounts(t *testing.T, db *gorm.DB, userID uint, followers, following int) {
	t.Helper()
	var user models.User
	require.NoError(t, db.First(&user, userID).Error)
	require.Equal(t, followers, user.FollowersCount)
	require.Equal(t, following, user.FollowingCount)
}

func TestAddFollow_UpdatesCountersAndRejectsDuplicate(t *testing.T) {
	db := openUserCounterTestDB(t)
	repo := NewUserRepository(db, nil, nil).(*userRepository)

	followerID := createUserForFollowCounterTest(t, db, "add_follower")
	followingID := createUserForFollowCounterTest(t, db, "add_following")

	require.NoError(t, repo.AddFollow(context.Background(), followerID, followingID))
	assertFollowCounts(t, db, followerID, 0, 1)
	assertFollowCounts(t, db, followingID, 1, 0)

	err := repo.AddFollow(context.Background(), followerID, followingID)
	require.Error(t, err)
	serviceErr, ok := errx.AsServiceError(err)
	require.True(t, ok, "expected service error for duplicate follow")
	require.Equal(t, errx.ErrCodeValidation, serviceErr.Code)

	var activeFollows int64
	require.NoError(t, db.Model(&models.Follow{}).Where("follower_id = ? AND following_id = ?", followerID, followingID).Count(&activeFollows).Error)
	require.Equal(t, int64(1), activeFollows, "duplicate follow must not create additional rows")

	assertFollowCounts(t, db, followerID, 0, 1)
	assertFollowCounts(t, db, followingID, 1, 0)
}

func TestRemoveFollow_UpdatesCountersAndRejectsMissingRelation(t *testing.T) {
	db := openUserCounterTestDB(t)
	repo := NewUserRepository(db, nil, nil).(*userRepository)

	followerID := createUserForFollowCounterTest(t, db, "remove_follower")
	followingID := createUserForFollowCounterTest(t, db, "remove_following")

	require.NoError(t, repo.AddFollow(context.Background(), followerID, followingID))
	assertFollowCounts(t, db, followerID, 0, 1)
	assertFollowCounts(t, db, followingID, 1, 0)

	require.NoError(t, repo.RemoveFollow(context.Background(), followerID, followingID))
	assertFollowCounts(t, db, followerID, 0, 0)
	assertFollowCounts(t, db, followingID, 0, 0)

	err := repo.RemoveFollow(context.Background(), followerID, followingID)
	require.Error(t, err)
	serviceErr, ok := errx.AsServiceError(err)
	require.True(t, ok, "expected service error when unfollowing non-followed user")
	require.Equal(t, errx.ErrCodeValidation, serviceErr.Code)

	assertFollowCounts(t, db, followerID, 0, 0)
	assertFollowCounts(t, db, followingID, 0, 0)
}
