package notification

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNotificationValidate(t *testing.T) {
	assert.NoError(t, (*Notification)(nil).Validate())

	valid := &Notification{Title: "title", Content: "content"}
	assert.NoError(t, valid.Validate())

	assert.ErrorIs(t, (&Notification{Title: "", Content: "content"}).Validate(), ErrTitleEmpty)
	assert.ErrorIs(t, (&Notification{Title: strings.Repeat("t", TitleMaxLength+1), Content: "content"}).Validate(), ErrTitleTooLong)
	assert.ErrorIs(t, (&Notification{Title: "title", Content: ""}).Validate(), ErrContentEmpty)
	assert.ErrorIs(t, (&Notification{Title: "title", Content: strings.Repeat("c", ContentMaxLength+1)}).Validate(), ErrContentTooLong)
}

func TestClampPriority(t *testing.T) {
	assert.Equal(t, MaxPriority, ClampPriority(MaxPriority+1))
	assert.Equal(t, MinPriority, ClampPriority(MinPriority-1))
	assert.Equal(t, 0, ClampPriority(0))
}

func TestNotificationStatusMethods(t *testing.T) {
	now := time.Now()
	n := &Notification{}
	assert.True(t, n.MarkAsRead(now))
	require.NotNil(t, n.ReadAt)
	assert.False(t, n.MarkAsRead(now))

	assert.True(t, (&Notification{Priority: 1}).IsHighPriority())
	assert.False(t, (&Notification{Priority: 0}).IsHighPriority())
	assert.True(t, (&Notification{Type: NotificationTypeSystem}).IsSystemNotification())
	assert.True(t, (&Notification{Type: NotificationTypeWelcome}).IsSystemNotification())
	assert.True(t, (&Notification{Type: NotificationTypeModeration}).IsSystemNotification())
	assert.False(t, (&Notification{Type: NotificationTypeNewPost}).IsSystemNotification())

	var nilNotification *Notification
	assert.False(t, nilNotification.MarkAsRead(now))
	assert.False(t, nilNotification.IsHighPriority())
	assert.False(t, nilNotification.IsSystemNotification())
	assert.NotPanics(t, func() { nilNotification.ApplyPriorityClamp() })
}

func TestApplyPriorityClamp(t *testing.T) {
	n := &Notification{Priority: MaxPriority + 3}
	n.ApplyPriorityClamp()
	assert.Equal(t, MaxPriority, n.Priority)
}
