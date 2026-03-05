// Package repository 提供数据访问层的常量定义
// 包括缓存过期时间(TTL)等配置常量
package repository

import "time"

// 统一的缓存过期时间 (TTL) 常量
const (
	ttlPostDetail         = 30 * time.Minute // 帖子详情
	ttlPostList           = 5 * time.Minute  // 帖子列表
	ttlCommunityDetail    = 30 * time.Minute // 社区详情
	ttlUserProfile        = 30 * time.Minute // 用户资料
	ttlVoteStatus         = 10 * time.Minute // 投票状态
	ttlSavedStatus        = 10 * time.Minute // 收藏状态
	ttlNotificationList   = 5 * time.Minute  // 通知列表
	ttlNotificationUnread = 5 * time.Minute  // 通知未读数
)
