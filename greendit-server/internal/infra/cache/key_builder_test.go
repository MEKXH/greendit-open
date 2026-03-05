package cache

import (
	"testing"
)

func TestCacheKeyBuilder_Build(t *testing.T) {
	builder := NewCacheKeyBuilder("greendit")

	tests := []struct {
		name     string
		parts    []string
		expected string
	}{
		{
			name:     "Simple key",
			parts:    []string{"user", "123"},
			expected: "greendit:user:123",
		},
		{
			name:     "Key with colon",
			parts:    []string{"post:views", "456"},
			expected: "greendit:post_COLON_views:456",
		},
		{
			name:     "Key with spaces",
			parts:    []string{"search", "hello world"},
			expected: "greendit:search:hello_SPACE_world",
		},
		{
			name:     "Key with multiple special chars",
			parts:    []string{"complex", "user:name*?[id]"},
			expected: "greendit:complex:user_COLON_name_STAR__QM__LB_id_RB_",
		},
		{
			name:     "Key with newlines",
			parts:    []string{"text", "line1\nline2\r"},
			expected: "greendit:text:line1_NL_line2_CR_",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := builder.Build(tt.parts...)
			if got != tt.expected {
				t.Errorf("Build() = %v, want %v", got, tt.expected)
			}
		})
	}
}
