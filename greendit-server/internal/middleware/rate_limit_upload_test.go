package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMemoryUploadRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// Limit is 10 requests per minute
	r.POST("/upload", MemoryUploadRateLimit(10, true), func(c *gin.Context) { c.Status(http.StatusOK) })

	ip := "192.168.1.100:12345"

	// First 10 requests should succeed
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/upload", nil)
		req.RemoteAddr = ip
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected request %d to pass, got status=%d", i+1, w.Code)
		}
	}

	// 11th request should be rate limited
	req := httptest.NewRequest(http.MethodPost, "/upload", nil)
	req.RemoteAddr = ip
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 11th request to be limited, got status=%d", w.Code)
	}

	// Different IP should still work
	ip2 := "192.168.1.101:54321"
	req2 := httptest.NewRequest(http.MethodPost, "/upload", nil)
	req2.RemoteAddr = ip2
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected request from different IP to pass, got status=%d", w2.Code)
	}
}

func TestMemoryUploadRateLimit_Disabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/upload", MemoryUploadRateLimit(10, false), func(c *gin.Context) { c.Status(http.StatusOK) })

	ip := "192.168.1.100:12345"

	// Should allow more than 10 requests
	for i := 0; i < 15; i++ {
		req := httptest.NewRequest(http.MethodPost, "/upload", nil)
		req.RemoteAddr = ip
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected request %d to pass when disabled, got status=%d", i+1, w.Code)
		}
	}
}
