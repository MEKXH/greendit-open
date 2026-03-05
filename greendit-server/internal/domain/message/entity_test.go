package message

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateContentAndRecipient(t *testing.T) {
	assert.ErrorIs(t, ValidateContent(" "), ErrContentEmpty)
	assert.ErrorIs(t, ValidateContent(strings.Repeat("a", ContentMaxLength+1)), ErrContentTooLong)
	assert.NoError(t, ValidateContent("hello"))

	assert.ErrorIs(t, ValidateRecipient(1, 1), ErrInvalidRecipient)
	assert.NoError(t, ValidateRecipient(1, 2))
}

func TestMessageValidate(t *testing.T) {
	assert.NoError(t, (*Message)(nil).Validate())

	msg := &Message{
		SenderID:    1,
		RecipientID: 2,
		Content:     "hi",
		Subject:     "subject",
	}
	assert.NoError(t, msg.Validate())

	msg.Subject = strings.Repeat("s", SubjectMaxLength+1)
	assert.ErrorIs(t, msg.Validate(), ErrSubjectTooLong)
}

func TestMessageReadAndDelivery(t *testing.T) {
	now := time.Now()
	msg := &Message{}
	assert.True(t, msg.MarkAsRead(now))
	require.NotNil(t, msg.ReadAt)
	assert.False(t, msg.MarkAsRead(now))

	msg2 := &Message{}
	assert.True(t, msg2.MarkAsDelivered(now))
	require.NotNil(t, msg2.DeliveredAt)
	assert.False(t, msg2.MarkAsDelivered(now))

	var nilMsg *Message
	assert.False(t, nilMsg.MarkAsRead(now))
	assert.False(t, nilMsg.MarkAsDelivered(now))
}

func TestCanRevokeAndRevoke(t *testing.T) {
	now := time.Now()
	msg := &Message{
		SenderID:    1,
		RecipientID: 2,
		Content:     "hello",
		CreatedAt:   now.Add(-time.Minute),
		UpdatedAt:   now.Add(-time.Minute),
	}
	assert.NoError(t, msg.CanRevoke(now))
	assert.NoError(t, msg.Revoke(now, 1, "  reason  "))

	assert.True(t, msg.IsRevoked)
	assert.Equal(t, RevokedContent, msg.Content)
	assert.Equal(t, uint(1), msg.RevokedBy)
	assert.Equal(t, "reason", msg.RevokeReason)
	require.NotNil(t, msg.RevokedAt)
	assert.Equal(t, now, msg.UpdatedAt)

	assert.ErrorIs(t, msg.CanRevoke(now), ErrAlreadyRevoked)

	expired := &Message{CreatedAt: now.Add(-RevokeWindow - time.Second)}
	assert.ErrorIs(t, expired.CanRevoke(now), ErrRevokeExpired)

	var nilMsg *Message
	assert.NoError(t, nilMsg.CanRevoke(now))
}

func TestRevokeThreshold(t *testing.T) {
	now := time.Now()
	assert.Equal(t, now.Add(-RevokeWindow), RevokeThreshold(now))
}
