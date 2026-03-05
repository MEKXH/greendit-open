package vote

import (
	"errors"
	"testing"
)

// TestValidateTargetType 测试校验投票目标类型
// 验证有效和Invalid的目标类型都能被正确识别
func TestValidateTargetType(t *testing.T) {
	tests := []struct {
		name       string
		targetType string
		wantErr    error
	}{
		{name: "valid post", targetType: TargetTypePost, wantErr: nil},
		{name: "valid comment", targetType: TargetTypeComment, wantErr: nil},
		{name: "invalid type", targetType: "story", wantErr: ErrInvalidTargetType},
		{name: "empty string", targetType: "", wantErr: ErrInvalidTargetType},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTargetType(tt.targetType)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ValidateTargetType(%q) = %v, want %v", tt.targetType, err, tt.wantErr)
			}
		})
	}
}

// TestDecide 测试投票决策逻辑
// 验证各种投票场景下的决策生成（新建、更新、取消、重复投票等）
func TestDecide(t *testing.T) {
	tests := []struct {
		name            string
		existing        ExistingVote
		voteType        int
		wantAction      VoteActionType
		wantScoreChange int
		wantUpChange    int
		wantDownChange  int
		wantErr         error
	}{
		// === 无既有投票 ===
		{
			name:            "new upvote",
			existing:        ExistingVote{Exists: false},
			voteType:        VoteTypeUpvote,
			wantAction:      VoteActionCreated,
			wantScoreChange: 1,
			wantUpChange:    1,
			wantDownChange:  0,
		},
		{
			name:            "new downvote",
			existing:        ExistingVote{Exists: false},
			voteType:        VoteTypeDownvote,
			wantAction:      VoteActionCreated,
			wantScoreChange: -1,
			wantUpChange:    0,
			wantDownChange:  1,
		},
		{
			name:            "cancel without existing vote",
			existing:        ExistingVote{Exists: false},
			voteType:        VoteTypeCancel,
			wantAction:      VoteActionRemoved,
			wantScoreChange: 0,
			wantUpChange:    0,
			wantDownChange:  0,
		},

		// === 既有 upvote ===
		{
			name:     "duplicate upvote",
			existing: ExistingVote{Exists: true, IsUpvote: true},
			voteType: VoteTypeUpvote,
			wantErr:  ErrDuplicateVote,
		},
		{
			name:            "flip upvote to downvote",
			existing:        ExistingVote{Exists: true, IsUpvote: true},
			voteType:        VoteTypeDownvote,
			wantAction:      VoteActionUpdated,
			wantScoreChange: -2, // downvote(-1) - upvote(1) = -2
			wantUpChange:    -1,
			wantDownChange:  1,
		},
		{
			name:            "cancel upvote",
			existing:        ExistingVote{Exists: true, IsUpvote: true},
			voteType:        VoteTypeCancel,
			wantAction:      VoteActionRemoved,
			wantScoreChange: -1, // 撤销 upvote
			wantUpChange:    -1,
			wantDownChange:  0,
		},

		// === 既有 downvote ===
		{
			name:     "duplicate downvote",
			existing: ExistingVote{Exists: true, IsUpvote: false},
			voteType: VoteTypeDownvote,
			wantErr:  ErrDuplicateVote,
		},
		{
			name:            "flip downvote to upvote",
			existing:        ExistingVote{Exists: true, IsUpvote: false},
			voteType:        VoteTypeUpvote,
			wantAction:      VoteActionUpdated,
			wantScoreChange: 2, // upvote(1) - downvote(-1) = 2
			wantUpChange:    1,
			wantDownChange:  -1,
		},
		{
			name:            "cancel downvote",
			existing:        ExistingVote{Exists: true, IsUpvote: false},
			voteType:        VoteTypeCancel,
			wantAction:      VoteActionRemoved,
			wantScoreChange: 1, // 撤销 downvote
			wantUpChange:    0,
			wantDownChange:  -1,
		},

		// === 无效投票类型 ===
		{
			name:     "invalid vote type 2",
			existing: ExistingVote{Exists: false},
			voteType: 2,
			wantErr:  ErrInvalidVoteType,
		},
		{
			name:     "invalid vote type -2",
			existing: ExistingVote{Exists: false},
			voteType: -2,
			wantErr:  ErrInvalidVoteType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision, err := Decide(tt.existing, tt.voteType)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("Decide() error = %v, want %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Decide() unexpected error: %v", err)
			}
			if decision.Action != tt.wantAction {
				t.Errorf("Action = %q, want %q", decision.Action, tt.wantAction)
			}
			if decision.ScoreChange != tt.wantScoreChange {
				t.Errorf("ScoreChange = %d, want %d", decision.ScoreChange, tt.wantScoreChange)
			}
			if decision.UpvotesChange != tt.wantUpChange {
				t.Errorf("UpvotesChange = %d, want %d", decision.UpvotesChange, tt.wantUpChange)
			}
			if decision.DownvotesChange != tt.wantDownChange {
				t.Errorf("DownvotesChange = %d, want %d", decision.DownvotesChange, tt.wantDownChange)
			}
		})
	}
}
