// Package message 提供私信相关的应用层服务与用例实现
// 包含 bot 回复历史相关的单元测试
package message

import (
	"testing"
	"time"

	appchat "greendit-server/internal/app/chat"
	domainmessage "greendit-server/internal/domain/message"

	"github.com/stretchr/testify/require"
)

func TestBuildHistoryFromMessages_ExcludesTriggerAndFutureMessages(t *testing.T) {
	t0 := time.Date(2026, 2, 16, 10, 0, 0, 0, time.UTC)
	t1 := t0.Add(1 * time.Minute)
	t2 := t1.Add(1 * time.Minute)

	msgs := []domainmessage.MessageWithMinimalUser{
		{
			ID:          12,
			SenderID:    100,
			RecipientID: 200,
			Content:     "this should be ignored",
			CreatedAt:   t2,
		},
		{
			ID:          11,
			SenderID:    100,
			RecipientID: 200,
			Content:     "trigger message",
			CreatedAt:   t1,
		},
		{
			ID:          10,
			SenderID:    200,
			RecipientID: 100,
			Content:     "old assistant reply",
			CreatedAt:   t0,
		},
	}

	history := buildHistoryFromMessages(msgs, 200, 11, t1)
	require.Equal(t, []appchat.HistoryMessage{
		{Role: "assistant", Content: "old assistant reply"},
	}, history)
}

func TestBuildHistoryFromMessages_ClassifiesRoleByIDsWhenUsersAreMissing(t *testing.T) {
	t0 := time.Date(2026, 2, 16, 9, 0, 0, 0, time.UTC)
	t1 := t0.Add(1 * time.Minute)

	msgs := []domainmessage.MessageWithMinimalUser{
		{
			ID:          21,
			SenderID:    2,
			RecipientID: 1,
			Content:     "assistant second",
			CreatedAt:   t1,
		},
		{
			ID:          20,
			SenderID:    1,
			RecipientID: 2,
			Content:     "user first",
			CreatedAt:   t0,
		},
	}

	history := buildHistoryFromMessages(msgs, 2, 0, time.Time{})
	require.Equal(t, []appchat.HistoryMessage{
		{Role: "user", Content: "user first"},
		{Role: "assistant", Content: "assistant second"},
	}, history)
}
