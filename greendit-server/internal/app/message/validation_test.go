// Package message 提供私信相关的应用层服务与用例实现
// 包含Message相关的单元测试
package message

import (
	"strings"
	"testing"

	domainmessage "greendit-server/internal/domain/message"

	"github.com/stretchr/testify/assert"
)

func TestValidateMessage(t *testing.T) {
	tests := []struct {
		name      string
		input     *domainmessage.Message
		wantError string
	}{
		{
			name: "valid message",
			input: &domainmessage.Message{
				SenderID:    1,
				RecipientID: 2,
				Content:     "Hello world",
				Subject:     "Greeting",
			},
			wantError: "",
		},
		{
			name: "empty content",
			input: &domainmessage.Message{
				SenderID:    1,
				RecipientID: 2,
				Content:     "",
			},
			wantError: "消息内容不能为空",
		},
		{
			name: "too long content",
			input: &domainmessage.Message{
				SenderID:    1,
				RecipientID: 2,
				Content:     strings.Repeat("a", 5001),
			},
			wantError: "消息内容长度过限",
		},
		{
			name: "too long subject",
			input: &domainmessage.Message{
				SenderID:    1,
				RecipientID: 2,
				Content:     "Hello",
				Subject:     strings.Repeat("s", 201),
			},
			wantError: "消息主题长度过限",
		},
		{
			name: "send to self",
			input: &domainmessage.Message{
				SenderID:    1,
				RecipientID: 1,
				Content:     "Hello",
			},
			wantError: "不允许向自己发送私信",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateMessage(tt.input)
			if tt.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
