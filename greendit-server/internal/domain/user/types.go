// Package user 定义用户相关的领域类型
package user

// PrivacySettingsUpdate 用户隐私设置的更新请求
// 字段使用指针以区分”未设置”和”显式设置为 false”
type PrivacySettingsUpdate struct {
	IsProfilePublic  *bool // 是否公开个人资料
	ShowBio          *bool // 是否显示简介
	ShowOnlineStatus *bool // 是否显示在线状态
	ShowEmail        *bool // 是否显示邮箱
	ShowCreatedAt    *bool // 是否显示注册时间

	ShowAge        *bool // 是否显示年龄
	ShowGender     *bool // 是否显示性别
	ShowAddress    *bool // 是否显示地址
	ShowBirthday   *bool // 是否显示生日
	ShowWebsite    *bool // 是否显示个人网站
	ShowOccupation *bool // 是否显示职业
	ShowInterests  *bool // 是否显示兴趣爱好

	IsPostsPublic      *bool // 是否公开帖子
	IsCommentsPublic   *bool // 是否公开评论
	IsSavedPostsPublic *bool // 是否公开收藏

	IsVoteHistoryPublic  *bool // 是否公开投票历史
	AllowPrivateMessages *bool // 是否允许接收私信
}

// Summary 用户摘要信息（用于关注列表等场景）
type Summary struct {
	ID         uint   // 用户ID
	Username   string // 用户名
	Avatar     string // 头像URL
	Karma      int    // 声誉值
	IsVerified bool   // 是否认证
}

// FollowStats 用户关注统计信息
type FollowStats struct {
	UserID         uint // 用户ID
	FollowersCount int  // 粉丝数量
	FollowingCount int  // 关注数量
}

// RegisterInput 用户注册输入
type RegisterInput struct {
	Username   string  // 用户名
	Email      string  // 邮箱
	Password   string  // 密码
	Age        *int    // 年龄
	Gender     *string // 性别
	Address    *string // 地址
	Birthday   *string // 生日
	Website    *string // 个人网站
	Occupation *string // 职业
	Interests  *string // 兴趣爱好
}

// LoginInput 用户登录输入
type LoginInput struct {
	Username string // 用户名或邮箱
	Password string // 密码
}
