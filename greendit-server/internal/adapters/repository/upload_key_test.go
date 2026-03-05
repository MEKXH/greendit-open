package repository

import (
	"regexp"
	"testing"
)

func TestGenerateRandomString(t *testing.T) {
	s := generateRandomString(16)
	if len(s) != 16 {
		t.Fatalf("expected length 16, got %d", len(s))
	}
	ok, _ := regexp.MatchString("^[a-zA-Z0-9]+$", s)
	if !ok {
		t.Fatalf("string contains invalid characters: %s", s)
	}
}
