// Package vote 定义投票领域实体与核心行为
package vote

import "errors"

// 投票目标类型常量
const (
	// TargetTypePost target帖子类型枚举值
	TargetTypePost = "post" // 帖子
	// TargetTypeComment target评论类型枚举值
	TargetTypeComment = "comment" // 评论
)

// 投票类型常量
const (
	// VoteTypeUpvote 投票赞成票类型枚举值
	VoteTypeUpvote = 1 // 点赞
	// VoteTypeDownvote 投票反对票类型枚举值
	VoteTypeDownvote = -1 // 点踩
	// VoteTypeCancel 投票取消类型枚举值
	VoteTypeCancel = 0 // 取消投票
)

var (
	// ErrInvalidTargetType 无效target类型时返回的错误
	ErrInvalidTargetType = errors.New("投票目标类型无效")
	// ErrInvalidVoteType 无效投票类型时返回的错误
	ErrInvalidVoteType = errors.New("投票类型无效")
	// ErrDuplicateVote 重复投票时返回的错误
	ErrDuplicateVote = errors.New("已对此内容投过相同类型的票")
)

// ExistingVote 当前用户对目标的既有投票状态
type ExistingVote struct {
	Exists   bool // 是否存在投票记录
	IsUpvote bool // 是否为点赞（否则为点踩）
}

// Decision 投票决策结果
type Decision struct {
	Action          VoteActionType // 操作类型（创建/更新/删除）
	ScoreChange     int            // 得分变化
	UpvotesChange   int            // 点赞数变化
	DownvotesChange int            // 点踩数变化
}

// ValidateTargetType 校验投票目标类型
func ValidateTargetType(targetType string) error {
	switch targetType {
	case TargetTypePost, TargetTypeComment:
		return nil
	default:
		return ErrInvalidTargetType
	}
}

// Decide 根据 投票与输入投票类型生成决策
func Decide(existing ExistingVote, voteType int) (Decision, error) {
	switch voteType {
	case VoteTypeUpvote, VoteTypeDownvote, VoteTypeCancel:
	default:
		return Decision{}, ErrInvalidVoteType
	}

	if existing.Exists {
		existingType := VoteTypeUpvote
		if !existing.IsUpvote {
			existingType = VoteTypeDownvote
		}

		switch voteType {
		case VoteTypeCancel:
			decision := Decision{
				Action:      VoteActionRemoved,
				ScoreChange: -existingType,
			}
			if existing.IsUpvote {
				decision.UpvotesChange = -1
			} else {
				decision.DownvotesChange = -1
			}
			return decision, nil
		case existingType:
			return Decision{}, ErrDuplicateVote
		default:
			decision := Decision{
				Action:      VoteActionUpdated,
				ScoreChange: voteType - existingType,
			}
			if voteType == VoteTypeUpvote {
				decision.UpvotesChange = 1
				decision.DownvotesChange = -1
			} else {
				decision.UpvotesChange = -1
				decision.DownvotesChange = 1
			}
			return decision, nil
		}
	}

	if voteType == VoteTypeCancel {
		return Decision{Action: VoteActionRemoved}, nil
	}

	decision := Decision{
		Action:      VoteActionCreated,
		ScoreChange: voteType,
	}
	if voteType == VoteTypeUpvote {
		decision.UpvotesChange = 1
	} else {
		decision.DownvotesChange = 1
	}
	return decision, nil
}
