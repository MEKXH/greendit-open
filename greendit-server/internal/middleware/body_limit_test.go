package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestBodySizeLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		limit          int64
		bodySize       int
		expectedStatus int
	}{
		{
			name:           "Small body should pass",
			limit:          100,
			bodySize:       50,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Body equal to limit should pass",
			limit:          100,
			bodySize:       100,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "Large body should fail (Content-Length check)",
			limit:          100,
			bodySize:       101,
			expectedStatus: http.StatusRequestEntityTooLarge,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := gin.New()
			r.Use(BodySizeLimit(tt.limit))
			r.POST("/test", func(c *gin.Context) {
				// Try to read body
				_, err := c.GetRawData()
				if err != nil {
					// http.MaxBytesReader returns error on read if limit exceeded
					// but usually Gin/net/http handles this before we get here if read happens
					// However, our middleware wraps Body.
					// If Content-Length is checked, we abort early.
					// If we are reading here, we want to see if it succeeds.
					c.Status(http.StatusRequestEntityTooLarge)
					return
				}
				c.Status(http.StatusOK)
			})

			body := strings.Repeat("a", tt.bodySize)
			req := httptest.NewRequest("POST", "/test", strings.NewReader(body))
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestBodySizeLimit_ReadError(t *testing.T) {
	// This test simulates a case where Content-Length is missing or small,
	// but the actual body is larger than the limit.
	// http.MaxBytesReader should return an error when reading past the limit.

	gin.SetMode(gin.TestMode)
	limit := int64(10)
	r := gin.New()
	r.Use(BodySizeLimit(limit))
	r.POST("/test", func(c *gin.Context) {
		// Attempt to read the full body
		// Should fail if body > limit
		_, err := c.GetRawData()
		if err != nil {
			// Expected error for MaxBytesReader
			c.Status(http.StatusRequestEntityTooLarge)
			return
		}
		c.Status(http.StatusOK)
	})

	// Create a request with a body larger than limit
	// But we don't set Content-Length to force read
	body := strings.Repeat("a", int(limit)+5)
	req := httptest.NewRequest("POST", "/test", strings.NewReader(body))
	// Force remove Content-Length so middleware's early check is bypassed
	req.ContentLength = -1

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Since we tried to read past limit, we expect error handled in handler
	// Note: In real server, server might close connection. In test recorder, we check status set by handler.
	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
}
