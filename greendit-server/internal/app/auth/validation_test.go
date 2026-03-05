// Package auth 提供认证相关的应用层服务与用例实现
// 包含认证相关的单元测试
package auth

import (
	"testing"

	domainuser "greendit-server/internal/domain/user"

	"github.com/stretchr/testify/assert"
)

func TestValidateRegisterInput(t *testing.T) {
	tests := []struct {
		name      string
		input     domainuser.RegisterInput
		wantError string
	}{
		{
			name: "valid input",
			input: domainuser.RegisterInput{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "Password123!",
			},
			wantError: "",
		},
		{
			name: "invalid username (too short)",
			input: domainuser.RegisterInput{
				Username: "te",
				Email:    "test@example.com",
				Password: "Password123!",
			},
			wantError: "用户名太短",
		},
		{
			name: "invalid username (chars)",
			input: domainuser.RegisterInput{
				Username: "test user",
				Email:    "test@example.com",
				Password: "Password123!",
			},
			wantError: "用户名只能包含字母、数字和下划线",
		},
		{
			name: "invalid email",
			input: domainuser.RegisterInput{
				Username: "testuser",
				Email:    "invalid-email",
				Password: "Password123!",
			},
			wantError: "无效的邮箱格式",
		},
		{
			name: "invalid password (too short)",
			input: domainuser.RegisterInput{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "123",
			},
			wantError: "密码至少需要6位",
		},
		{
			name: "invalid password (complexity)",
			input: domainuser.RegisterInput{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password",
			},
			wantError: "密码必须包含至少一个大写字母",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateRegisterInput(tt.input)
			if tt.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateLoginInput(t *testing.T) {
	tests := []struct {
		name      string
		input     domainuser.LoginInput
		wantError string
	}{
		{
			name: "valid input",
			input: domainuser.LoginInput{
				Username: "testuser",
				Password: "password123",
			},
			wantError: "",
		},
		{
			name: "empty username",
			input: domainuser.LoginInput{
				Username: "",
				Password: "password123",
			},
			wantError: "用户名不能为空",
		},
		{
			name: "empty password",
			input: domainuser.LoginInput{
				Username: "testuser",
				Password: "",
			},
			wantError: "密码不能为空",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateLoginInput(tt.input)
			if tt.wantError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
