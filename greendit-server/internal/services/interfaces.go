// Package services 服务层接口定义
// 该包目前仅保留 ServiceManager，用于应用启动与资源生命周期管理
package services

import (
	appauth "greendit-server/internal/app/auth"
	appbot "greendit-server/internal/app/bot"
	appchat "greendit-server/internal/app/chat"
	appcomment "greendit-server/internal/app/comment"
	appcommunity "greendit-server/internal/app/community"
	appmessage "greendit-server/internal/app/message"
	appnotification "greendit-server/internal/app/notification"
	apppost "greendit-server/internal/app/post"
	apptag "greendit-server/internal/app/tag"
	appupload "greendit-server/internal/app/upload"
	appuser "greendit-server/internal/app/user"
	appvote "greendit-server/internal/app/vote"
	"time"
)

// ServiceManager 服务管理器接口
// 用于管理和依赖注入所有服务
type ServiceManager interface {
	// 获取各种服务实例
	AuthService() appauth.Service
	UserService() appuser.Service
	PostService() apppost.Service
	CommentService() appcomment.Service
	CommunityService() appcommunity.Service
	TagService() apptag.Service
	VoteService() appvote.Service
	MessageService() appmessage.Service
	NotificationService() appnotification.Service
	UploadService() appupload.Service
	BotService() appbot.Service
	ChatService() appchat.Service
	// GetCurrentTime 获取当前时间（用于测试和时间处理）
	GetCurrentTime() time.Time
	// Shutdown 关闭所有服务，释放资源
	Shutdown()
}
