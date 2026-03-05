package user

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateUsername(t *testing.T) {
	assert.ErrorIs(t, ValidateUsername("ab"), ErrUsernameTooShort)
	assert.ErrorIs(t, ValidateUsername(strings.Repeat("a", UsernameMaxLength+1)), ErrUsernameTooLong)
	assert.ErrorIs(t, ValidateUsername("bad name"), ErrUsernameInvalid)
	assert.NoError(t, ValidateUsername("good_name"))
}

func TestValidateEmail(t *testing.T) {
	assert.ErrorIs(t, ValidateEmail("bad-mail"), ErrEmailInvalid)
	assert.NoError(t, ValidateEmail("test@example.com"))
}

func TestValidatePassword(t *testing.T) {
	assert.ErrorIs(t, ValidatePassword("12345"), ErrPasswordTooShort)
	assert.NoError(t, ValidatePassword("123456"))
}

func TestValidatePasswordComplexity(t *testing.T) {
	assert.ErrorIs(t, ValidatePasswordComplexity("Ab1!"), ErrPasswordLengthInvalid)
	assert.ErrorIs(t, ValidatePasswordComplexity("ab1!ab1!"), ErrPasswordNoUpper)
	assert.ErrorIs(t, ValidatePasswordComplexity("AB1!AB1!"), ErrPasswordNoLower)
	assert.ErrorIs(t, ValidatePasswordComplexity("Abc!Abc!"), ErrPasswordNoNumber)
	assert.ErrorIs(t, ValidatePasswordComplexity("Abc1Abc1"), ErrPasswordNoSpecial)
	assert.NoError(t, ValidatePasswordComplexity("Abc1!abc"))
}

func TestUserProfileAndFlags(t *testing.T) {
	var nilUser *User
	assert.Nil(t, nilUser.Profile())
	assert.False(t, nilUser.IsSystemAdmin())
	assert.False(t, nilUser.CanReceivePrivateMessages())
	assert.NotPanics(t, func() { nilUser.ApplyPrivacyUpdate(nil) })

	now := time.Now()
	age := 20
	u := &User{
		ID:           1,
		Username:     "alice",
		Email:        "alice@example.com",
		Karma:        10,
		OnlineStatus: true,
		SystemRole:   SystemRoleAdmin,
		CreatedAt:    now,
		Age:          &age,
		PrivacySettings: PrivacySettings{
			AllowPrivateMessages: true,
		},
		FollowersCount: 3,
		FollowingCount: 5,
	}

	profile := u.Profile()
	require.NotNil(t, profile)
	assert.Equal(t, u.ID, profile.ID)
	assert.Equal(t, u.Username, profile.Username)
	assert.Equal(t, u.SystemRole, profile.SystemRole)
	assert.Equal(t, u.FollowersCount, profile.FollowersCount)
	assert.True(t, u.IsSystemAdmin())
	assert.True(t, u.CanReceivePrivateMessages())
	assert.True(t, profile.IsAdmin())
}

func TestApplyPrivacyUpdate(t *testing.T) {
	showEmail := true
	allowPM := false
	showBio := true

	u := &User{
		PrivacySettings: PrivacySettings{
			ShowEmail:            false,
			AllowPrivateMessages: true,
			ShowBio:              false,
		},
	}

	u.ApplyPrivacyUpdate(&PrivacySettingsUpdate{
		ShowEmail:            &showEmail,
		AllowPrivateMessages: &allowPM,
		ShowBio:              &showBio,
	})

	assert.True(t, u.PrivacySettings.ShowEmail)
	assert.False(t, u.PrivacySettings.AllowPrivateMessages)
	assert.True(t, u.PrivacySettings.ShowBio)
}

func TestApplyPrivacyUpdate_MultiFieldAndNilUpdate(t *testing.T) {
	u := &User{
		PrivacySettings: PrivacySettings{
			IsProfilePublic:      true,
			ShowOnlineStatus:     false,
			ShowAddress:          false,
			IsPostsPublic:        true,
			IsVoteHistoryPublic:  false,
			AllowPrivateMessages: true,
			ShowBio:              true,
		},
	}

	// nil update should keep state unchanged
	before := u.PrivacySettings
	u.ApplyPrivacyUpdate(nil)
	assert.Equal(t, before, u.PrivacySettings)

	profilePublic := false
	showOnline := true
	showAddress := true
	postsPublic := false
	voteHistoryPublic := true

	u.ApplyPrivacyUpdate(&PrivacySettingsUpdate{
		IsProfilePublic:     &profilePublic,
		ShowOnlineStatus:    &showOnline,
		ShowAddress:         &showAddress,
		IsPostsPublic:       &postsPublic,
		IsVoteHistoryPublic: &voteHistoryPublic,
		// ShowBio and AllowPrivateMessages intentionally omitted to verify unchanged behavior
	})

	assert.False(t, u.PrivacySettings.IsProfilePublic)
	assert.True(t, u.PrivacySettings.ShowOnlineStatus)
	assert.True(t, u.PrivacySettings.ShowAddress)
	assert.False(t, u.PrivacySettings.IsPostsPublic)
	assert.True(t, u.PrivacySettings.IsVoteHistoryPublic)
	assert.True(t, u.PrivacySettings.ShowBio)
	assert.True(t, u.PrivacySettings.AllowPrivateMessages)
}

func TestApplyPrivacyUpdate_AllFieldsMapped(t *testing.T) {
	trueVal := true
	falseVal := false

	u := &User{
		PrivacySettings: PrivacySettings{
			IsProfilePublic:      false,
			ShowBio:              false,
			ShowOnlineStatus:     false,
			ShowEmail:            false,
			ShowCreatedAt:        false,
			ShowAge:              false,
			ShowGender:           false,
			ShowAddress:          false,
			ShowBirthday:         false,
			ShowWebsite:          false,
			ShowOccupation:       false,
			ShowInterests:        false,
			IsPostsPublic:        false,
			IsCommentsPublic:     false,
			IsSavedPostsPublic:   false,
			IsVoteHistoryPublic:  false,
			AllowPrivateMessages: false,
		},
	}

	u.ApplyPrivacyUpdate(&PrivacySettingsUpdate{
		IsProfilePublic:     &trueVal,
		ShowBio:             &trueVal,
		ShowOnlineStatus:    &trueVal,
		ShowEmail:           &trueVal,
		ShowCreatedAt:       &trueVal,
		ShowAge:             &trueVal,
		ShowGender:          &trueVal,
		ShowAddress:         &trueVal,
		ShowBirthday:        &trueVal,
		ShowWebsite:         &trueVal,
		ShowOccupation:      &trueVal,
		ShowInterests:       &trueVal,
		IsPostsPublic:       &trueVal,
		IsCommentsPublic:    &trueVal,
		IsSavedPostsPublic:  &trueVal,
		IsVoteHistoryPublic: &trueVal,
		// explicitly set false to verify false can be written through pointer fields
		AllowPrivateMessages: &falseVal,
	})

	assert.True(t, u.PrivacySettings.IsProfilePublic)
	assert.True(t, u.PrivacySettings.ShowBio)
	assert.True(t, u.PrivacySettings.ShowOnlineStatus)
	assert.True(t, u.PrivacySettings.ShowEmail)
	assert.True(t, u.PrivacySettings.ShowCreatedAt)
	assert.True(t, u.PrivacySettings.ShowAge)
	assert.True(t, u.PrivacySettings.ShowGender)
	assert.True(t, u.PrivacySettings.ShowAddress)
	assert.True(t, u.PrivacySettings.ShowBirthday)
	assert.True(t, u.PrivacySettings.ShowWebsite)
	assert.True(t, u.PrivacySettings.ShowOccupation)
	assert.True(t, u.PrivacySettings.ShowInterests)
	assert.True(t, u.PrivacySettings.IsPostsPublic)
	assert.True(t, u.PrivacySettings.IsCommentsPublic)
	assert.True(t, u.PrivacySettings.IsSavedPostsPublic)
	assert.True(t, u.PrivacySettings.IsVoteHistoryPublic)
	assert.False(t, u.PrivacySettings.AllowPrivateMessages)
}

func TestRoleHelpers(t *testing.T) {
	assert.Equal(t, SystemRoleAdmin, NormalizeSystemRole(" Admin "))
	assert.Equal(t, SystemRoleUser, NormalizeSystemRole("unknown"))
	assert.True(t, SystemRoleAdmin.IsAdmin())
	assert.False(t, SystemRoleUser.IsAdmin())
}
