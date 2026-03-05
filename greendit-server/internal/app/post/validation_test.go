// Package post 提供帖子相关的应用层服务与用例实现
// 包含Post创建、更新等输入校验逻辑
package post

import (
	"strings"
	"testing"

	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/errx"
)

func TestValidateCreateInput(t *testing.T) {
	validBlocks := []domainpost.ContentBlockInput{
		{Type: domainpost.BlockTypeText, Content: "hello"},
	}

	tests := []struct {
		name    string
		input   CreateInput
		wantErr string // substring; empty = no error
	}{
		{
			name:    "valid minimal input",
			input:   CreateInput{Input: domainpost.CreateInput{Title: "My Post", UserID: 1, CommunityID: 1, ContentBlocks: validBlocks}},
			wantErr: "",
		},
		{
			name:    "empty title",
			input:   CreateInput{Input: domainpost.CreateInput{Title: "", UserID: 1, CommunityID: 1, ContentBlocks: validBlocks}},
			wantErr: "帖子标题不能为空",
		},
		{
			name:    "whitespace-only title",
			input:   CreateInput{Input: domainpost.CreateInput{Title: "   ", UserID: 1, CommunityID: 1, ContentBlocks: validBlocks}},
			wantErr: "帖子标题不能为空",
		},
		{
			name:    "title exceeds max length",
			input:   CreateInput{Input: domainpost.CreateInput{Title: strings.Repeat("a", domainpost.TitleMaxLength+1), UserID: 1, CommunityID: 1, ContentBlocks: validBlocks}},
			wantErr: "帖子标题长度超限",
		},
		{
			name:    "title exactly at max length is valid",
			input:   CreateInput{Input: domainpost.CreateInput{Title: strings.Repeat("a", domainpost.TitleMaxLength), UserID: 1, CommunityID: 1, ContentBlocks: validBlocks}},
			wantErr: "",
		},
		{
			name:    "no content blocks",
			input:   CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: nil}},
			wantErr: "帖子至少需要一个内容块",
		},
		{
			name:    "empty content blocks slice",
			input:   CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: []domainpost.ContentBlockInput{}}},
			wantErr: "帖子至少需要一个内容块",
		},
		{
			name: "invalid block type",
			input: CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: []domainpost.ContentBlockInput{
				{Type: "executable", Content: "bad"},
			}}},
			wantErr: "不支持的内容块类型",
		},
		{
			name: "text block content exceeds limit",
			input: CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: []domainpost.ContentBlockInput{
				{Type: domainpost.BlockTypeText, Content: strings.Repeat("x", domainpost.ContentMaxLength+1)},
			}}},
			wantErr: "内容块内容长度超限",
		},
		{
			name: "link block content exceeds limit",
			input: CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: []domainpost.ContentBlockInput{
				{Type: domainpost.BlockTypeLink, Content: strings.Repeat("x", domainpost.ContentMaxLength+1)},
			}}},
			wantErr: "内容块内容长度超限",
		},
		{
			name: "image block content length not checked",
			input: CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: []domainpost.ContentBlockInput{
				{Type: domainpost.BlockTypeImage, Content: strings.Repeat("x", domainpost.ContentMaxLength+1)},
			}}},
			wantErr: "", // image Content is a URL, length limit only applies to text/link
		},
		{
			name: "block title exceeds limit",
			input: CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: []domainpost.ContentBlockInput{
				{Type: domainpost.BlockTypeText, Content: "ok", Title: strings.Repeat("t", domainpost.BlockTitleMaxLength+1)},
			}}},
			wantErr: "内容块标题长度超限",
		},
		{
			name:    "too many content blocks",
			input:   CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: makeBlocks(domainpost.MaxContentBlocks + 1)}},
			wantErr: "内容块数量超限",
		},
		{
			name:    "exactly max content blocks is valid",
			input:   CreateInput{Input: domainpost.CreateInput{Title: "Title", UserID: 1, CommunityID: 1, ContentBlocks: makeBlocks(domainpost.MaxContentBlocks)}},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateCreateInput(tt.input)
			assertValidationResult(t, "validateCreateInput", err, tt.wantErr)
		})
	}
}

func TestPrepareSummary(t *testing.T) {
	tests := []struct {
		name        string
		input       domainpost.CreateInput
		wantSummary string // expected Summary field after prepareSummary
	}{
		{
			name: "explicit summary preserved",
			input: domainpost.CreateInput{
				Summary: "My summary",
				ContentBlocks: []domainpost.ContentBlockInput{
					{Type: domainpost.BlockTypeText, Content: "body text"},
				},
			},
			wantSummary: "My summary",
		},
		{
			name: "empty summary auto-generated from text block",
			input: domainpost.CreateInput{
				Summary: "",
				ContentBlocks: []domainpost.ContentBlockInput{
					{Type: domainpost.BlockTypeText, Content: "auto generated text"},
				},
			},
			wantSummary: "auto generated text",
		},
		{
			name: "empty summary falls back to link block content",
			input: domainpost.CreateInput{
				Summary: "",
				ContentBlocks: []domainpost.ContentBlockInput{
					{Type: domainpost.BlockTypeImage, Content: "img.png"},
					{Type: domainpost.BlockTypeLink, Content: "link description"},
				},
			},
			wantSummary: "link description",
		},
		{
			name: "empty summary with no text/link blocks stays empty",
			input: domainpost.CreateInput{
				Summary: "",
				ContentBlocks: []domainpost.ContentBlockInput{
					{Type: domainpost.BlockTypeImage, Content: "img.png"},
				},
			},
			wantSummary: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := prepareSummary(tt.input)
			if got != tt.wantSummary {
				t.Errorf("prepareSummary() = %q, want %q", got, tt.wantSummary)
			}
		})
	}
}

func TestValidateUpdateInput(t *testing.T) {
	tests := []struct {
		name    string
		input   UpdateInput
		wantErr string
	}{
		{
			name: "valid title-only update",
			input: UpdateInput{
				PostID:  1,
				UserID:  1,
				Updates: map[string]interface{}{"title": "New Title"},
			},
			wantErr: "",
		},
		{
			name: "valid summary-only update",
			input: UpdateInput{
				PostID:  1,
				UserID:  1,
				Updates: map[string]interface{}{"summary": "New summary"},
			},
			wantErr: "",
		},
		{
			name: "unknown fields only — no valid update",
			input: UpdateInput{
				PostID:  1,
				UserID:  1,
				Updates: map[string]interface{}{"status": "locked", "unknown": "x"},
			},
			wantErr: "没有有效的更新字段",
		},
		{
			name: "empty updates map — no valid update",
			input: UpdateInput{
				PostID:  1,
				UserID:  1,
				Updates: map[string]interface{}{},
			},
			wantErr: "没有有效的更新字段",
		},
		{
			name: "nil updates map but content blocks provided",
			input: UpdateInput{
				PostID:        1,
				UserID:        1,
				Updates:       nil,
				ContentBlocks: []domainpost.ContentBlockInput{{Type: domainpost.BlockTypeText, Content: "new"}},
			},
			wantErr: "",
		},
		{
			name: "content blocks with invalid type",
			input: UpdateInput{
				PostID:        1,
				UserID:        1,
				Updates:       map[string]interface{}{"title": "T"},
				ContentBlocks: []domainpost.ContentBlockInput{{Type: "bad", Content: "x"}},
			},
			wantErr: "不支持的内容块类型",
		},
		{
			name: "content blocks text content too long",
			input: UpdateInput{
				PostID:        1,
				UserID:        1,
				Updates:       map[string]interface{}{"title": "T"},
				ContentBlocks: []domainpost.ContentBlockInput{{Type: domainpost.BlockTypeText, Content: strings.Repeat("z", domainpost.ContentMaxLength+1)}},
			},
			wantErr: "内容块内容长度超限",
		},
		{
			name: "unknown fields stripped, valid field remains",
			input: UpdateInput{
				PostID:  1,
				UserID:  1,
				Updates: map[string]interface{}{"title": "OK", "injected": "evil"},
			},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validateUpdateInput(tt.input)
			assertValidationResult(t, "validateUpdateInput", err, tt.wantErr)
		})
	}
}

// TestValidateUpdateInputCleansFields verifies that validateUpdateInput strips
// non-whitelisted keys and returns only allowed fields.
func TestValidateUpdateInputCleansFields(t *testing.T) {
	input := UpdateInput{
		PostID:  1,
		UserID:  1,
		Updates: map[string]interface{}{"title": "Good", "injected": "evil", "summary": "Also good"},
	}
	cleaned, err := validateUpdateInput(input)
	if err != nil {
		t.Fatalf("validateUpdateInput() unexpected error: %v", err)
	}
	if _, ok := cleaned["injected"]; ok {
		t.Error("validateUpdateInput() did not strip 'injected' field")
	}
	if cleaned["title"] != "Good" {
		t.Errorf("validateUpdateInput() title = %v, want \"Good\"", cleaned["title"])
	}
	if cleaned["summary"] != "Also good" {
		t.Errorf("validateUpdateInput() summary = %v, want \"Also good\"", cleaned["summary"])
	}
}

// --- helpers ---

func makeBlocks(n int) []domainpost.ContentBlockInput {
	blocks := make([]domainpost.ContentBlockInput, n)
	for i := range blocks {
		blocks[i] = domainpost.ContentBlockInput{Type: domainpost.BlockTypeText, Content: "x"}
	}
	return blocks
}

func assertValidationResult(t *testing.T, fn string, err error, wantErr string) {
	t.Helper()
	if wantErr == "" {
		if err != nil {
			t.Fatalf("%s() unexpected error: %v", fn, err)
		}
		return
	}
	if err == nil {
		t.Fatalf("%s() expected error containing %q, got nil", fn, wantErr)
	}
	if !errx.IsCode(err, errx.ErrCodeValidation) {
		t.Errorf("%s() error code = %v, want VALIDATION_ERROR", fn, err)
	}
	if !strings.Contains(err.Error(), wantErr) {
		t.Errorf("%s() error = %q, want substring %q", fn, err.Error(), wantErr)
	}
}
