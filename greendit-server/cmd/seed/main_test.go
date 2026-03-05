package main

import (
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestWeightedChoice_ReturnsValidIndex(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	weights := []int{1, 3, 6}

	idx := weightedChoice(weights, r)
	if idx < 0 || idx >= len(weights) {
		t.Fatalf("expected valid index, got %d", idx)
	}
}

func TestPickCommunityID_PrefersPreferredList(t *testing.T) {
	r := rand.New(rand.NewSource(2))
	all := []int{101, 102, 103, 104, 105}
	preferred := []int{104, 105}

	for i := 0; i < 20; i++ {
		id := pickCommunityID(preferred, all, r, 1.0)
		if id != 104 && id != 105 {
			t.Fatalf("expected preferred community, got %d", id)
		}
	}
}

func TestGeneratePostPayload_ProducesRealisticFields(t *testing.T) {
	r := rand.New(rand.NewSource(3))
	title, blocks := generatePostPayload(r, 108)

	if title == "" {
		t.Fatal("expected non-empty title")
	}
	if len(blocks) == 0 {
		t.Fatal("expected at least one content block")
	}
	if blocks[0].Type != "text" {
		t.Fatalf("expected text block, got %q", blocks[0].Type)
	}
	if blocks[0].Content == "" {
		t.Fatal("expected non-empty content")
	}
}

func TestBuildSeedUsername_UsesPrefixAndIndex(t *testing.T) {
	got := buildSeedUsername("runabc", 7)
	if got != "u_runabc_00007" {
		t.Fatalf("unexpected username: %s", got)
	}
	if len(got) > 20 {
		t.Fatalf("username exceeds max length: %d", len(got))
	}
}

func TestBuildSeedRunTag_DefaultWhenEmpty(t *testing.T) {
	got := buildSeedRunTag("")
	if got == "" {
		t.Fatal("expected non-empty run tag")
	}
	if len(got) > 6 {
		t.Fatalf("expected short tag, got len=%d tag=%s", len(got), got)
	}
}

func TestNormalizeRunTag_LongInputHashedAndBounded(t *testing.T) {
	got := normalizeRunTag("run_20260304163305_extremely_long", 6)
	if len(got) != 6 {
		t.Fatalf("expected len 6, got %d", len(got))
	}
}

func TestBuildCommunityName_UsesRunTag(t *testing.T) {
	got := buildCommunityName("abc123", 9)
	if got != "comm_abc123_0009" {
		t.Fatalf("unexpected community name: %s", got)
	}
}

func TestBuildUserProfiles_AllowsTokenEvenWhenUserIDMissing(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	tokens := []string{"tok1", "tok2"}
	ids := []int{0, 0}
	communities := []int{1, 2, 3}

	profiles := buildUserProfiles(tokens, ids, communities, r)
	if len(profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(profiles))
	}
}

func TestMakePostJobs_ReturnsImmediately(t *testing.T) {
	done := make(chan struct{})
	go func() {
		_ = makePostJobs(1000, 2)
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatal("makePostJobs should return immediately and produce asynchronously")
	}
}

func TestRegisterWithRetry_RetriesTransientServerError(t *testing.T) {
	oldBaseURL := baseURL
	defer func() { baseURL = oldBaseURL }()

	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/auth/register" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		attempts++
		w.Header().Set("Content-Type", "application/json")
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":500,"message":"temporary"}`))
			return
		}

		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"code":201,"message":"ok","data":{"id":1}}`))
	}))
	defer srv.Close()

	baseURL = srv.URL
	status, _, _, err := registerWithRetry(RegisterRequest{
		Username: "u_test_00001",
		Email:    "u_test_00001@test.com",
		Password: defaultUserPassword,
	}, 3, func(time.Duration) {})
	if err != nil {
		t.Fatalf("expected retry to succeed, got err: %v", err)
	}
	if status != http.StatusCreated {
		t.Fatalf("expected 201, got %d", status)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestRegisterWithRetry_DoesNotRetryValidationError(t *testing.T) {
	oldBaseURL := baseURL
	defer func() { baseURL = oldBaseURL }()

	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":400,"message":"bad request"}`))
	}))
	defer srv.Close()

	baseURL = srv.URL
	status, _, _, err := registerWithRetry(RegisterRequest{
		Username: "u_test_00002",
		Email:    "u_test_00002@test.com",
		Password: defaultUserPassword,
	}, 3, func(time.Duration) {})
	if err == nil {
		t.Fatal("expected validation error, got nil")
	}
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", status)
	}
	if attempts != 1 {
		t.Fatalf("expected 1 attempt, got %d", attempts)
	}
}

func TestGetEnvNonNegativeInt_AllowsZero(t *testing.T) {
	key := "SEED_TEST_NON_NEGATIVE_INT"
	_ = os.Unsetenv(key)

	if got := getEnvNonNegativeInt(key, 7); got != 7 {
		t.Fatalf("expected fallback 7, got %d", got)
	}

	if err := os.Setenv(key, "0"); err != nil {
		t.Fatalf("setenv failed: %v", err)
	}
	defer os.Unsetenv(key)

	if got := getEnvNonNegativeInt(key, 7); got != 0 {
		t.Fatalf("expected 0, got %d", got)
	}
}
