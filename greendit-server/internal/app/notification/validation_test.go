// Package notification 提供通知相关的应用层服务与用例实现
// 包含Notification相关的单元测试
package notification

import (
	"strings"
	"testing"

	domainnotification "greendit-server/internal/domain/notification"

	"github.com/stretchr/testify/assert"
)

func TestValidateNotification(t *testing.T) {
	tests := []struct {
		name      string
		input     *domainnotification.Notification
		wantError string
	}{
		{
			name: "valid notification",
			input: &domainnotification.Notification{
				Title:   "New Post",
				Content: "You have a new post",
				UserID:  1,
			},
			wantError: "",
		},
		{
			name: "empty title",
			input: &domainnotification.Notification{
				Title:   "",
				Content: "You have a new post",
				UserID:  1,
			},
			wantError: "通知标题不能为空",
		},
		{
			name: "too long title",
			input: &domainnotification.Notification{
				Title:   strings.Repeat("a", 201),
				Content: "You have a new post",
				UserID:  1,
			},
			wantError: "通知标题长度超限",
		},
		{
			name: "empty content",
			input: &domainnotification.Notification{
				Title:   "New Post",
				Content: "",
				UserID:  1,
			},
			wantError: "通知内容不能为空",
		},
		{
			name: "too long content",
			input: &domainnotification.Notification{
				Title:   "New Post",
				Content: strings.Repeat("a", 2001),
				UserID:  1,
			},
			wantError: "通知内容长度超限",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateNotification(tt.input)
			if tt.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
