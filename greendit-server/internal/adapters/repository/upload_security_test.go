package repository

import (
	"testing"
)

func TestValidateFileOwnership(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		userID   uint
		expected bool
	}{
		{
			name:     "Valid ownership - image",
			key:      "images/user_1/123456_abc.jpg",
			userID:   1,
			expected: true,
		},
		{
			name:     "Valid ownership - document",
			key:      "document/user_1/123456_abc.pdf",
			userID:   1,
			expected: true,
		},
		{
			name:     "Invalid ownership - different user",
			key:      "images/user_2/123456_abc.jpg",
			userID:   1,
			expected: false,
		},
		{
			name:     "Invalid ownership - user ID in filename (path traversal attempt)",
			key:      "images/user_10/user_1_fake.jpg",
			userID:   1,
			expected: false,
		},
		{
			name:     "Invalid ownership - user ID as nested folder",
			key:      "images/user_10/user_1/file.jpg",
			userID:   1,
			expected: false,
		},
		{
			name:     "Invalid ownership - substring match (user_10 vs user_1)",
			key:      "images/user_10/123456_abc.jpg",
			userID:   1,
			expected: false,
		},
		{
			name:     "Invalid ownership - substring match (user_1 vs user_10)",
			key:      "images/user_1/123456_abc.jpg",
			userID:   10,
			expected: false,
		},
		{
			name:     "Invalid ownership - no user path",
			key:      "images/public/123456_abc.jpg",
			userID:   1,
			expected: false,
		},
		{
			name:     "Invalid ownership - nested path (strict structure enforcement)",
			key:      "nested/path/user_123/file.jpg",
			userID:   123,
			expected: false,
		},
		{
			name:     "Invalid ownership - path traversal to another user",
			key:      "images/user_1/../user_2/secret.jpg",
			userID:   1,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := validateFileOwnership(tt.key, tt.userID)
			if result != tt.expected {
				t.Errorf("validateFileOwnership(%q, %d) = %v, want %v", tt.key, tt.userID, result, tt.expected)
			}
		})
	}
}
