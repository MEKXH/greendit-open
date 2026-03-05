// Package vote 定义投票相关的领域类型
package vote

// VoteActionType 投票操作类型
type VoteActionType string

const (
	// VoteActionCreated 创建新投票记录
	VoteActionCreated VoteActionType = "created" // 创建投票
	// VoteActionUpdated 更新已有投票记录
	VoteActionUpdated VoteActionType = "updated" // 更新投票
	// VoteActionRemoved 删除投票记录
	VoteActionRemoved VoteActionType = "removed" // 移除投票
)

// UserVoteStatus 用户投票状态
type UserVoteStatus int

const (
	// UserVoteNone 用户当前未投票
	UserVoteNone UserVoteStatus = 0 // 未投票
	// UserVoteUpvote 用户当前为点赞状态
	UserVoteUpvote UserVoteStatus = 1 // 已点赞
	// UserVoteDownvote 用户当前为点踩状态
	UserVoteDownvote UserVoteStatus = -1 // 已点踩
)

// Result 一次投票操作后的结果
type Result struct {
	TargetID   uint           // 目标ID（帖子或评论ID）
	TargetType string         // 目标类型（post 或 comment）
	Score      int            // 最新得分
	Upvotes    int            // 点赞数
	Downvotes  int            // 点踩数
	UserVote   UserVoteStatus // 当前用户投票状态
	Action     VoteActionType // 本次操作类型
	Message    string         // 操作结果消息
}
