package upload

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGetFileTypeInfo 测试获取文件类型信息
// 验证文件扩展名规范化和大文件类型识别功能
func TestGetFileTypeInfo(t *testing.T) {
	ext, info, ok := GetFileTypeInfo("avatar.JPG")
	if !ok {
		t.Fatalf("expected jpg to be supported")
	}
	if ext != ".jpg" {
		t.Fatalf("expected normalized ext .jpg, got %s", ext)
	}
	if info.Category != CategoryImage {
		t.Fatalf("expected category %s, got %s", CategoryImage, info.Category)
	}
}

// TestNormalizeContentType 测试 MIME 类型规范化
// 验证能够正确剥离 MIME 类型中的字符集参数
func TestNormalizeContentType(t *testing.T) {
	got := NormalizeContentType("text/plain; charset=utf-8")
	if got != "text/plain" {
		t.Fatalf("expected text/plain, got %s", got)
	}
}

func TestNormalizeContentType_NoParameter(t *testing.T) {
	got := NormalizeContentType("application/json")
	assert.Equal(t, "application/json", got)
}

func TestGetFileTypeInfoByExt(t *testing.T) {
	info, ok := GetFileTypeInfoByExt(".JPG")
	assert.True(t, ok)
	assert.Equal(t, CategoryImage, info.Category)

	unknown, ok := GetFileTypeInfoByExt(".unknown")
	assert.False(t, ok)
	assert.Equal(t, FileTypeInfo{}, unknown)
}
