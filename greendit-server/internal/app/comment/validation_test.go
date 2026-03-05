// Package comment 提供评论相关的应用层服务与用例实现
// 包含评论相关的单元测试
package comment

import (
	"strings"
	"testing"

	domaincomment "greendit-server/internal/domain/comment"

	"github.com/stretchr/testify/assert"
)

func TestValidateCreateInput(t *testing.T) {
	tests := []struct {
		name      string
		input     domaincomment.CreateInput
		wantError string
	}{
		{
			name: "valid input",
			input: domaincomment.CreateInput{
				Content: "This is a comment",
				UserID:  1,
				PostID:  1,
			},
			wantError: "",
		},
		{
			name: "empty content",
			input: domaincomment.CreateInput{
				Content: "",
				UserID:  1,
				PostID:  1,
			},
			wantError: "评论内容不能为空",
		},
		{
			name: "too long content",
			input: domaincomment.CreateInput{
				Content: strings.Repeat("a", 5001),
				UserID:  1,
				PostID:  1,
			},
			wantError: "评论内容长度超限",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCreateInput(tt.input)
			if tt.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateUpdateInput(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantError string
	}{
		{
			name:      "valid update",
			content:   "Updated comment",
			wantError: "",
		},
		{
			name:      "empty update",
			content:   "",
			wantError: "评论内容不能为空",
		},
		{
			name:      "too long update",
			content:   strings.Repeat("a", 5001),
			wantError: "评论内容长度超限",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateUpdateInput(tt.content)
			if tt.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
