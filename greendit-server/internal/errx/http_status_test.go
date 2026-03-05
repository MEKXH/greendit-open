package errx

import (
	"net/http"
	"testing"
)

func TestHTTPStatusFromCode(t *testing.T) {
	tests := []struct {
		name   string
		code   string
		status int
	}{
		{name: "not found", code: ErrCodeNotFound, status: http.StatusNotFound},
		{name: "unauthorized", code: ErrCodeUnauthorized, status: http.StatusUnauthorized},
		{name: "forbidden", code: ErrCodeForbidden, status: http.StatusForbidden},
		{name: "validation", code: ErrCodeValidation, status: http.StatusBadRequest},
		{name: "duplicate", code: ErrCodeDuplicate, status: http.StatusConflict},
		{name: "timeout", code: ErrCodeTimeout, status: http.StatusGatewayTimeout},
		{name: "rate limit", code: ErrCodeRateLimit, status: http.StatusTooManyRequests},
		{name: "unavailable", code: ErrCodeUnavailable, status: http.StatusServiceUnavailable},
		{name: "unknown", code: "UNKNOWN_CODE", status: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HTTPStatusFromCode(tt.code); got != tt.status {
				t.Fatalf("HTTPStatusFromCode(%q) = %d, want %d", tt.code, got, tt.status)
			}
		})
	}
}
