package repository

import (
	"strings"
	"testing"
)

func TestValidateStringLength(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		min       int
		max       int
		fieldName string
		wantErr   bool
	}{
		{
			name:      "Valid length",
			input:     "hello",
			min:       1,
			max:       10,
			fieldName: "test",
			wantErr:   false,
		},
		{
			name:      "Too short",
			input:     "",
			min:       1,
			max:       10,
			fieldName: "test",
			wantErr:   true,
		},
		{
			name:      "Too long",
			input:     "hello world",
			min:       1,
			max:       5,
			fieldName: "test",
			wantErr:   true,
		},
		{
			name:      "Unicode characters count as 1",
			input:     "你好世界", // 4 chars
			min:       1,
			max:       5,
			fieldName: "test",
			wantErr:   false,
		},
		{
			name:      "Unicode characters too long",
			input:     "你好世界你好世界", // 8 chars
			min:       1,
			max:       5,
			fieldName: "test",
			wantErr:   true,
		},
		{
			name:      "Exact min length",
			input:     "a",
			min:       1,
			max:       10,
			fieldName: "test",
			wantErr:   false,
		},
		{
			name:      "Exact max length",
			input:     "abcde",
			min:       1,
			max:       5,
			fieldName: "test",
			wantErr:   false,
		},
		{
			name:      "Zero min length allowed",
			input:     "",
			min:       0,
			max:       10,
			fieldName: "test",
			wantErr:   false,
		},
		{
			name:      "Massive string",
			input:     strings.Repeat("a", 10001),
			min:       0,
			max:       10000,
			fieldName: "test",
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateStringLength(tt.input, tt.min, tt.max, tt.fieldName)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateStringLength() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
