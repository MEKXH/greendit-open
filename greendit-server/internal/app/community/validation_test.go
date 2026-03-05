// Package community 提供社区相关的应用层服务与用例实现
// 包含Community相关的单元测试
package community

import (
	"strings"
	"testing"

	domaincommunity "greendit-server/internal/domain/community"

	"github.com/stretchr/testify/assert"
)

func TestValidateCreateInput(t *testing.T) {
	tests := []struct {
		name      string
		input     domaincommunity.CreateInput
		wantError string
	}{
		{
			name: "valid input",
			input: domaincommunity.CreateInput{
				Name:        "golang",
				Title:       "Go Programming Language",
				Description: "All about Go",
				Rules:       "Be nice",
				OwnerID:     1,
			},
			wantError: "",
		},
		{
			name: "invalid name (too short)",
			input: domaincommunity.CreateInput{
				Name:    "go",
				Title:   "Go Programming Language",
				OwnerID: 1,
			},
			wantError: "社区名称长度必须在3-21字符之间",
		},
		{
			name: "invalid name (reserved)",
			input: domaincommunity.CreateInput{
				Name:    "admin",
				Title:   "Administrator",
				OwnerID: 1,
			},
			wantError: "社区名称不能使用保留字",
		},
		{
			name: "invalid title (empty)",
			input: domaincommunity.CreateInput{
				Name:    "golang",
				Title:   "",
				OwnerID: 1,
			},
			wantError: "社区标题不能为空",
		},
		{
			name: "invalid title (too long)",
			input: domaincommunity.CreateInput{
				Name:    "golang",
				Title:   strings.Repeat("a", 101),
				OwnerID: 1,
			},
			wantError: "社区标题长度超限",
		},
		{
			name: "invalid description (too long)",
			input: domaincommunity.CreateInput{
				Name:        "golang",
				Title:       "Go",
				Description: strings.Repeat("a", 2001),
				OwnerID:     1,
			},
			wantError: "社区描述长度超限",
		},
		{
			name: "invalid rules (too long)",
			input: domaincommunity.CreateInput{
				Name:    "golang",
				Title:   "Go",
				Rules:   strings.Repeat("a", 5001),
				OwnerID: 1,
			},
			wantError: "社区规则长度超限",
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
		updates   map[string]interface{}
		wantError string
	}{
		{
			name: "valid updates",
			updates: map[string]interface{}{
				"title":       "New Title",
				"description": "New Description",
			},
			wantError: "",
		},
		{
			name: "invalid title (empty)",
			updates: map[string]interface{}{
				"title": "",
			},
			wantError: "社区标题不能为空",
		},
		{
			name: "invalid title (too long)",
			updates: map[string]interface{}{
				"title": strings.Repeat("a", 101),
			},
			wantError: "社区标题长度超限",
		},
		{
			name: "invalid description (too long)",
			updates: map[string]interface{}{
				"description": strings.Repeat("a", 2001),
			},
			wantError: "社区描述长度超限",
		},
		{
			name: "invalid rules (too long)",
			updates: map[string]interface{}{
				"rules": strings.Repeat("a", 5001),
			},
			wantError: "社区规则长度超限",
		},
		{
			name: "no valid fields",
			updates: map[string]interface{}{
				"invalid_field": "some value",
			},
			wantError: "没有有效的更新字段",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleaned, err := validateUpdateInput(tt.updates)
			if tt.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, cleaned)
				// 检查返回的字段均为合法字段
				for k := range cleaned {
					_, ok := domaincommunity.AllowedUpdateFields[k]
					assert.True(t, ok)
				}
			}
		})
	}
}
