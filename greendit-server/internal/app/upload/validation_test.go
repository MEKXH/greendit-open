// Package upload 提供上传相关的应用层服务与用例实现
// 包含上传相关的单元测试
package upload

import (
	"testing"

	domainupload "greendit-server/internal/domain/upload"
	"greendit-server/internal/errx"
)

func TestValidateImageInput(t *testing.T) {
	tests := []struct {
		name    string
		input   ImageInput
		wantErr string // substring expected in error message; empty means no error
	}{
		{
			name:    "valid image input",
			input:   ImageInput{FileName: "photo.jpg", Size: 1024},
			wantErr: "",
		},
		{
			name:    "empty file name",
			input:   ImageInput{FileName: "", Size: 1024},
			wantErr: "文件名不能为空",
		},
		{
			name:    "whitespace-only file name",
			input:   ImageInput{FileName: "   ", Size: 1024},
			wantErr: "文件名不能为空",
		},
		{
			name:    "unsupported extension",
			input:   ImageInput{FileName: "photo.exe", Size: 1024},
			wantErr: "不支持的图片格式",
		},
		{
			name:    "not an image category (pdf)",
			input:   ImageInput{FileName: "doc.pdf", Size: 1024},
			wantErr: "不支持的图片格式",
		},
		{
			name:    "size exceeds limit",
			input:   ImageInput{FileName: "big.png", Size: 11 << 20}, // 11MB > 10MB limit
			wantErr: "图片文件大小不能超过",
		},
		{
			name:    "size exactly at limit is valid",
			input:   ImageInput{FileName: "exact.png", Size: 10 << 20}, // exactly 10MB
			wantErr: "",
		},
		{
			name:    "zero size is valid (streaming; size unknown)",
			input:   ImageInput{FileName: "stream.png", Size: 0},
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateImageInput(tt.input)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateImageInput() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateImageInput() expected error containing %q, got nil", tt.wantErr)
			}
			if !errx.IsCode(err, errx.ErrCodeValidation) {
				t.Errorf("validateImageInput() error code = %v, want VALIDATION_ERROR", err)
			}
			if got := err.Error(); !contains(got, tt.wantErr) {
				t.Errorf("validateImageInput() error = %q, want substring %q", got, tt.wantErr)
			}
		})
	}
}

func TestValidateFileInput(t *testing.T) {
	tests := []struct {
		name    string
		input   FileInput
		wantErr string
	}{
		{
			name:    "valid file input",
			input:   FileInput{FileName: "report.pdf", Size: 1024, Category: "document"},
			wantErr: "",
		},
		{
			name:    "empty file name",
			input:   FileInput{FileName: "", Size: 1024, Category: "document"},
			wantErr: "文件名不能为空",
		},
		{
			name:    "empty category",
			input:   FileInput{FileName: "report.pdf", Size: 1024, Category: ""},
			wantErr: "缺少文件分类",
		},
		{
			name:    "invalid category",
			input:   FileInput{FileName: "report.pdf", Size: 1024, Category: "malware"},
			wantErr: "文件分类不合法",
		},
		{
			name:    "category normalization (uppercase accepted)",
			input:   FileInput{FileName: "report.pdf", Size: 1024, Category: "Document"},
			wantErr: "",
		},
		{
			name:    "unsupported extension",
			input:   FileInput{FileName: "hack.bat", Size: 1024, Category: "document"},
			wantErr: "不支持的文件格式",
		},
		{
			name:    "category mismatch (pdf is document, not image)",
			input:   FileInput{FileName: "report.pdf", Size: 1024, Category: "image"},
			wantErr: "文件类型与分类不匹配",
		},
		{
			name:    "size exceeds category limit",
			input:   FileInput{FileName: "huge.pdf", Size: 51 << 20, Category: "document"}, // 51MB > 50MB pdf limit
			wantErr: "文件大小不能超过",
		},
		{
			name:    "size exactly at limit is valid",
			input:   FileInput{FileName: "max.pdf", Size: 50 << 20, Category: "document"}, // exactly 50MB
			wantErr: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateFileInput(tt.input)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateFileInput() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateFileInput() expected error containing %q, got nil", tt.wantErr)
			}
			if !errx.IsCode(err, errx.ErrCodeValidation) {
				t.Errorf("validateFileInput() error code = %v, want VALIDATION_ERROR", err)
			}
			if got := err.Error(); !contains(got, tt.wantErr) {
				t.Errorf("validateFileInput() error = %q, want substring %q", got, tt.wantErr)
			}
		})
	}
}

func TestValidateDeleteInput(t *testing.T) {
	tests := []struct {
		name    string
		fileURL string
		wantErr string
	}{
		{
			name:    "valid URL",
			fileURL: "https://bucket.cos.ap-beijing.myqcloud.com/images/user_1/abc.jpg",
			wantErr: "",
		},
		{
			name:    "empty URL",
			fileURL: "",
			wantErr: "无效的文件URL",
		},
		{
			name:    "whitespace URL",
			fileURL: "   ",
			wantErr: "无效的文件URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateDeleteInput(tt.fileURL)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateDeleteInput() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validateDeleteInput() expected error containing %q, got nil", tt.wantErr)
			}
			if !errx.IsCode(err, errx.ErrCodeValidation) {
				t.Errorf("validateDeleteInput() error code = %v, want VALIDATION_ERROR", err)
			}
			if got := err.Error(); !contains(got, tt.wantErr) {
				t.Errorf("validateDeleteInput() error = %q, want substring %q", got, tt.wantErr)
			}
		})
	}
}

// TestDomainCategoryConsistency verifies domain/upload is the single source of truth
// for category constants used across the upload module.
func TestDomainCategoryConsistency(t *testing.T) {
	expected := map[string]string{
		"image":    domainupload.CategoryImage,
		"document": domainupload.CategoryDocument,
		"video":    domainupload.CategoryVideo,
		"audio":    domainupload.CategoryAudio,
		"archive":  domainupload.CategoryArchive,
	}
	for literal, constant := range expected {
		if literal != constant {
			t.Errorf("domain category constant mismatch: literal %q != constant %q", literal, constant)
		}
	}
}

// contains checks if s contains substr.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
