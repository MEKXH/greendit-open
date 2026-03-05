// Package user 定义用户领域实体与核心行为
package user

import (
	"errors"
	"regexp"
	"time"
	"unicode"
	"unicode/utf8"
)

// 领域约束常量
const (
	// UsernameMinLength 用户名最小长度限制
	UsernameMinLength = 3 // 用户名最小长度
	// UsernameMaxLength 用户名最大长度限制
	UsernameMaxLength = 20 // 用户名最大长度
	// PasswordMinLength 密码最小长度限制
	PasswordMinLength = 6 // 密码最小长度
)

// 领域错误（单一真源）
var (
	// ErrUsernameTooShort 用户名过短时返回的错误
	ErrUsernameTooShort = errors.New("用户名太短")
	// ErrUsernameTooLong 用户名过长时返回的错误
	ErrUsernameTooLong = errors.New("用户名太长")
	// ErrUsernameInvalid 用户名格式无效时返回的错误
	ErrUsernameInvalid = errors.New("用户名只能包含字母、数字和下划线")
	// ErrEmailInvalid 邮箱无效时返回的错误
	ErrEmailInvalid = errors.New("无效的邮箱格式")
	// ErrPasswordTooShort 密码过短时返回的错误
	ErrPasswordTooShort = errors.New("密码至少需要6位")
	// ErrPasswordNoUpper 密码缺少大写字母时返回的错误
	ErrPasswordNoUpper = errors.New("密码必须包含至少一个大写字母")
	// ErrPasswordNoLower 密码缺少小写字母时返回的错误
	ErrPasswordNoLower = errors.New("密码必须包含至少一个小写字母")
	// ErrPasswordNoNumber 密码缺少数字时返回的错误
	ErrPasswordNoNumber = errors.New("密码必须包含至少一个数字")
	// ErrPasswordNoSpecial 密码缺少特殊字符时返回的错误
	ErrPasswordNoSpecial = errors.New("密码必须包含至少一个特殊字符")
	// ErrPasswordLengthInvalid 密码长度无效时返回的错误
	ErrPasswordLengthInvalid = errors.New("密码长度必须至少为 8 位")
)

// 用户名与邮箱格式校验正则
var (
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	emailRegex    = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
)

// ValidateUsername 校验用户名
func ValidateUsername(username string) error {
	length := utf8.RuneCountInString(username)
	if length < UsernameMinLength {
		return ErrUsernameTooShort
	}
	if length > UsernameMaxLength {
		return ErrUsernameTooLong
	}
	if !usernameRegex.MatchString(username) {
		return ErrUsernameInvalid
	}
	return nil
}

// ValidateEmail 校验邮箱
func ValidateEmail(email string) error {
	if !emailRegex.MatchString(email) {
		return ErrEmailInvalid
	}
	return nil
}

// ValidatePassword 校验密码
func ValidatePassword(password string) error {
	if utf8.RuneCountInString(password) < PasswordMinLength {
		return ErrPasswordTooShort
	}
	return nil
}

// ValidatePasswordComplexity 验证密码复杂度
func ValidatePasswordComplexity(password string) error {
	var (
		hasMinLen  = false
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	if len(password) >= 8 {
		hasMinLen = true
	}

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasMinLen {
		return ErrPasswordLengthInvalid
	}
	if !hasUpper {
		return ErrPasswordNoUpper
	}
	if !hasLower {
		return ErrPasswordNoLower
	}
	if !hasNumber {
		return ErrPasswordNoNumber
	}
	if !hasSpecial {
		return ErrPasswordNoSpecial
	}

	return nil
}

// User 用户领域实体（聚合根）
// 该实体不依赖任何基础设施或框架类型
type User struct {
	ID           uint       // 用户唯一标识ID
	Username     string     // 用户名（登录名称）
	Email        string     // 邮箱地址
	Avatar       string     // 头像URL
	Bio          string     // 个人简介
	Karma        int        // 用户声誉值（通过发帖、评论、投票获得）
	OnlineStatus bool       // 在线状态
	SystemRole   SystemRole // 系统角色（普通用户/管理员）
	CreatedAt    time.Time  // 账户创建时间

	Age        *int       // 年龄
	Gender     string     // 性别
	Address    string     // 地址
	Birthday   *time.Time // 生日
	Website    string     // 个人网站
	Occupation string     // 职业
	Interests  string     // 兴趣爱好

	PrivacySettings PrivacySettings // 隐私设置
	FollowersCount  int             // 粉丝数量
	FollowingCount  int             // 关注数量
}

// Profile 返回用户的领域资料视图
func (u *User) Profile() *Profile {
	if u == nil {
		return nil
	}
	return &Profile{
		ID:           u.ID,
		Username:     u.Username,
		Email:        u.Email,
		Avatar:       u.Avatar,
		Bio:          u.Bio,
		Karma:        u.Karma,
		OnlineStatus: u.OnlineStatus,
		SystemRole:   u.SystemRole,
		CreatedAt:    u.CreatedAt,

		Age:        u.Age,
		Gender:     u.Gender,
		Address:    u.Address,
		Birthday:   u.Birthday,
		Website:    u.Website,
		Occupation: u.Occupation,
		Interests:  u.Interests,

		PrivacySettings: u.PrivacySettings,
		FollowersCount:  u.FollowersCount,
		FollowingCount:  u.FollowingCount,
	}
}

// IsSystemAdmin 判断用户是否为系统管理员
func (u *User) IsSystemAdmin() bool {
	if u == nil {
		return false
	}
	return u.SystemRole == SystemRoleAdmin
}

// CanReceivePrivateMessages 判断用户是否允许接收私信
func (u *User) CanReceivePrivateMessages() bool {
	if u == nil {
		return false
	}
	return u.PrivacySettings.AllowPrivateMessages
}

// ApplyPrivacyUpdate 应用隐私设置更新
// 仅更新请求中显式提供的字段（非 nil）
func (u *User) ApplyPrivacyUpdate(update *PrivacySettingsUpdate) {
	if u == nil || update == nil {
		return
	}

	if update.IsProfilePublic != nil {
		u.PrivacySettings.IsProfilePublic = *update.IsProfilePublic
	}
	if update.ShowBio != nil {
		u.PrivacySettings.ShowBio = *update.ShowBio
	}
	if update.ShowOnlineStatus != nil {
		u.PrivacySettings.ShowOnlineStatus = *update.ShowOnlineStatus
	}
	if update.ShowEmail != nil {
		u.PrivacySettings.ShowEmail = *update.ShowEmail
	}
	if update.ShowCreatedAt != nil {
		u.PrivacySettings.ShowCreatedAt = *update.ShowCreatedAt
	}

	if update.ShowAge != nil {
		u.PrivacySettings.ShowAge = *update.ShowAge
	}
	if update.ShowGender != nil {
		u.PrivacySettings.ShowGender = *update.ShowGender
	}
	if update.ShowAddress != nil {
		u.PrivacySettings.ShowAddress = *update.ShowAddress
	}
	if update.ShowBirthday != nil {
		u.PrivacySettings.ShowBirthday = *update.ShowBirthday
	}
	if update.ShowWebsite != nil {
		u.PrivacySettings.ShowWebsite = *update.ShowWebsite
	}
	if update.ShowOccupation != nil {
		u.PrivacySettings.ShowOccupation = *update.ShowOccupation
	}
	if update.ShowInterests != nil {
		u.PrivacySettings.ShowInterests = *update.ShowInterests
	}

	if update.IsPostsPublic != nil {
		u.PrivacySettings.IsPostsPublic = *update.IsPostsPublic
	}
	if update.IsCommentsPublic != nil {
		u.PrivacySettings.IsCommentsPublic = *update.IsCommentsPublic
	}
	if update.IsSavedPostsPublic != nil {
		u.PrivacySettings.IsSavedPostsPublic = *update.IsSavedPostsPublic
	}

	if update.IsVoteHistoryPublic != nil {
		u.PrivacySettings.IsVoteHistoryPublic = *update.IsVoteHistoryPublic
	}
	if update.AllowPrivateMessages != nil {
		u.PrivacySettings.AllowPrivateMessages = *update.AllowPrivateMessages
	}
}
