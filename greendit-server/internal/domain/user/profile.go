// Package user 定义用户资料相关的领域类型
package user

import "time"

// PrivacySettings 用户隐私设置
type PrivacySettings struct {
	IsProfilePublic  bool // 是否公开个人资料
	ShowBio          bool // 是否显示简介
	ShowOnlineStatus bool // 是否显示在线状态
	ShowEmail        bool // 是否显示邮箱
	ShowCreatedAt    bool // 是否显示注册时间

	ShowAge        bool // 是否显示年龄
	ShowGender     bool // 是否显示性别
	ShowAddress    bool // 是否显示地址
	ShowBirthday   bool // 是否显示生日
	ShowWebsite    bool // 是否显示个人网站
	ShowOccupation bool // 是否显示职业
	ShowInterests  bool // 是否显示兴趣爱好

	IsPostsPublic      bool // 是否公开帖子
	IsCommentsPublic   bool // 是否公开评论
	IsSavedPostsPublic bool // 是否公开收藏

	IsVoteHistoryPublic  bool // 是否公开投票历史
	AllowPrivateMessages bool // 是否允许接收私信
}

// Profile 用户资料领域视图
type Profile struct {
	ID           uint       // 用户ID
	Username     string     // 用户名
	Email        string     // 邮箱
	Avatar       string     // 头像URL
	Bio          string     // 个人简介
	Karma        int        // 声誉值
	OnlineStatus bool       // 在线状态
	SystemRole   SystemRole // 系统角色
	CreatedAt    time.Time  // 创建时间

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
