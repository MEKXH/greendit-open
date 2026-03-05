// Package dto 投票相关的数据传输对象
package dto

import domainvote "greendit-server/internal/domain/vote"

// VoteRequest 投票请求结构体
// 定义对Post或评论进行投票时需要提供的数据
type VoteRequest struct {
	VoteType int `json:"vote_type" binding:"min=-1,max=1" example:"1"` // 投票类型：1=赞成票(upvote)，-1=反对票(downvote)，0=取消投票
}

// VoteResponseDTO 投票响应数据传输对象
// 包含投票操作后的完整状态信息，用于前端更新UI
type VoteResponseDTO struct {
	// 目标对象信息
	TargetID   uint   `json:"target_id"`   // 被投票的帖子或评论ID
	TargetType string `json:"target_type"` // "post" 或 "comment"

	// 投票结果
	Score     int                       `json:"score"`     // 更新后的总分
	Upvotes   int                       `json:"upvotes"`   // 点赞数
	Downvotes int                       `json:"downvotes"` // 点踩数
	UserVote  domainvote.UserVoteStatus `json:"user_vote"` // 用户当前投票状态
	Action    domainvote.VoteActionType `json:"action"`    // 执行的操作类型

	// 成功Message
	Message string `json:"message"` // 操作成功消息
}
