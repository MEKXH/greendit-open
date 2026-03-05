// Package handlers 公共处理函数的单元测试
package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestGetPaginationParams(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name          string
		query         string
		expectedPage  int
		expectedLimit int
	}{
		{
			name:          "Default values",
			query:         "",
			expectedPage:  1,
			expectedLimit: 10,
		},
		{
			name:          "Custom values",
			query:         "?page=2&limit=20",
			expectedPage:  2,
			expectedLimit: 20,
		},
		{
			name:          "Large limit (should be capped at 100)",
			query:         "?limit=1000",
			expectedPage:  1,
			expectedLimit: 100, // Fixed: now capped at 100
		},
		{
			name:          "Negative values",
			query:         "?page=-1&limit=-10",
			expectedPage:  1,  // Fixed: normalized to 1
			expectedLimit: 10, // Fixed: normalized to 10
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req, _ := http.NewRequest("GET", "/"+tt.query, nil)
			c.Request = req

			params := GetPaginationParams(c)

			assert.Equal(t, tt.expectedPage, params.Page, "Page mismatch")
			assert.Equal(t, tt.expectedLimit, params.Limit, "Limit mismatch")
		})
	}
}

func TestGetUserIDFromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		input    interface{}
		exists   bool
		expected uint
		ok       bool
	}{
		{
			name:   "Missing user_id",
			exists: false,
			ok:     false,
		},
		{
			name:     "Uint user_id",
			input:    uint(123),
			exists:   true,
			expected: 123,
			ok:       true,
		},
		{
			name:     "Int user_id",
			input:    int(456),
			exists:   true,
			expected: 456,
			ok:       true,
		},
		{
			name:     "Uint8 user_id",
			input:    uint8(12),
			exists:   true,
			expected: 12,
			ok:       true,
		},
		{
			name:     "Uint16 user_id",
			input:    uint16(34),
			exists:   true,
			expected: 34,
			ok:       true,
		},
		{
			name:     "Uint32 user_id",
			input:    uint32(56),
			exists:   true,
			expected: 56,
			ok:       true,
		},
		{
			name:     "Uint64 user_id",
			input:    uint64(78),
			exists:   true,
			expected: 78,
			ok:       true,
		},
		{
			name:     "Int8 user_id",
			input:    int8(9),
			exists:   true,
			expected: 9,
			ok:       true,
		},
		{
			name:     "Int16 user_id",
			input:    int16(10),
			exists:   true,
			expected: 10,
			ok:       true,
		},
		{
			name:     "Int32 user_id",
			input:    int32(11),
			exists:   true,
			expected: 11,
			ok:       true,
		},
		{
			name:     "Int64 user_id",
			input:    int64(12),
			exists:   true,
			expected: 12,
			ok:       true,
		},
		{
			name:     "Float64 integer user_id",
			input:    float64(13),
			exists:   true,
			expected: 13,
			ok:       true,
		},
		{
			name:     "String user_id",
			input:    "789",
			exists:   true,
			expected: 789,
			ok:       true,
		},
		{
			name:   "Negative int user_id",
			input:  -1,
			exists: true,
			ok:     false,
		},
		{
			name:   "Negative int64 user_id",
			input:  int64(-2),
			exists: true,
			ok:     false,
		},
		{
			name:   "Negative float user_id",
			input:  -1.0,
			exists: true,
			ok:     false,
		},
		{
			name:   "Invalid string user_id",
			input:  "abc",
			exists: true,
			ok:     false,
		},
		{
			name:   "Non-integer float user_id",
			input:  12.5,
			exists: true,
			ok:     false,
		},
		{
			name:   "Unsupported type",
			input:  true,
			exists: true,
			ok:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req, _ := http.NewRequest("GET", "/", nil)
			c.Request = req

			if tt.exists {
				c.Set("user_id", tt.input)
			}

			got, ok := GetUserIDFromContext(c)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestGetFileCategoryFromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name     string
		value    interface{}
		exists   bool
		expected string
		ok       bool
	}{
		{
			name:   "Missing file_category",
			exists: false,
			ok:     false,
		},
		{
			name:   "Non-string category",
			value:  123,
			exists: true,
			ok:     false,
		},
		{
			name:   "Empty category",
			value:  "",
			exists: true,
			ok:     true,
		},
		{
			name:     "Valid category",
			value:    "document",
			exists:   true,
			expected: "document",
			ok:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			req, _ := http.NewRequest("GET", "/", nil)
			c.Request = req

			if tt.exists {
				c.Set("file_category", tt.value)
			}

			got, ok := GetFileCategoryFromContext(c)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestCreateUpdateMapFromEntries(t *testing.T) {
	nonEmpty := "value"
	empty := ""

	result := CreateUpdateMapFromEntries(
		UpdateMapEntry{Key: "title", Value: "hello"},
		UpdateMapEntry{Key: "empty_title", Value: ""},
		UpdateMapEntry{Key: "description", Value: &nonEmpty},
		UpdateMapEntry{Key: "empty_description", Value: &empty},
		UpdateMapEntry{Key: "nil_description", Value: (*string)(nil)},
		UpdateMapEntry{Key: "count", Value: 3},
		UpdateMapEntry{Key: "total", Value: int64(9)},
		UpdateMapEntry{Key: "flag", Value: true},
		UpdateMapEntry{Key: "nil_value", Value: nil},
	)

	assert.Equal(t, "hello", result["title"])
	assert.Equal(t, "value", result["description"])
	assert.Equal(t, 3, result["count"])
	assert.Equal(t, int64(9), result["total"])
	assert.Equal(t, true, result["flag"])

	_, hasEmptyTitle := result["empty_title"]
	_, hasEmptyDesc := result["empty_description"]
	_, hasNilDesc := result["nil_description"]
	_, hasNilValue := result["nil_value"]
	assert.False(t, hasEmptyTitle)
	assert.False(t, hasEmptyDesc)
	assert.False(t, hasNilDesc)
	assert.False(t, hasNilValue)
}
