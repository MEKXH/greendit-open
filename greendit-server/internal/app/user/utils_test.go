package user

import "testing"

func TestValidateOrderBy(t *testing.T) {
	allowed := map[string]bool{
		"created_at": true,
		"karma":      true,
	}

	if got := ValidateOrderBy("created_at", allowed); got != "created_at" {
		t.Fatalf("expected created_at, got %q", got)
	}

	if got := ValidateOrderBy("unknown", allowed); got != "" {
		t.Fatalf("expected empty for unsupported field, got %q", got)
	}

	if got := ValidateOrderBy("created_at", nil); got != "" {
		t.Fatalf("expected empty when allowed map is nil, got %q", got)
	}

	if got := ValidateOrderBy("created_at", map[string]bool{}); got != "" {
		t.Fatalf("expected empty when allowed map is empty, got %q", got)
	}
}
