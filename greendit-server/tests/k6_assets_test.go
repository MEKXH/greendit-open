package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestK6ScriptsExist(t *testing.T) {
	t.Parallel()

	paths := []string{
		"../scripts/k6/smoke.js",
		"../scripts/k6/stress.js",
		"../scripts/k6/stress_all.js",
		"../scripts/k6/endpoint_max.js",
		"../scripts/k6/run_endpoint_max_all.ps1",
		"../scripts/k6/run_endpoint_max_all.sh",
	}

	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("expected k6 script to exist: %s (err=%v)", path, err)
		}
	}
}

func TestMakefileUsesK6ForSmokeAndStress(t *testing.T) {
	t.Parallel()

	content, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}
	text := string(content)

	if !strings.Contains(text, "k6") {
		t.Fatalf("expected Makefile to reference k6")
	}

	if strings.Contains(text, "python scripts/smoke_test.py") {
		t.Fatalf("expected smoke target not to use manual python script")
	}

	if strings.Contains(text, "go run tests/cmd/stress/main.go") {
		t.Fatalf("expected stress target not to use custom go stress harness")
	}

	if !strings.Contains(text, "stress-all:") {
		t.Fatalf("expected Makefile to expose stress-all target for full API pressure testing")
	}
	if !strings.Contains(text, "endpoint-max:") {
		t.Fatalf("expected Makefile to expose endpoint-max target for per-endpoint ceiling testing")
	}
	if !strings.Contains(text, "endpoint-max-all:") {
		t.Fatalf("expected Makefile to expose endpoint-max-all target for full per-endpoint sequence testing")
	}

	if !strings.Contains(text, "scripts/k6/stress_all.js") {
		t.Fatalf("expected Makefile to reference scripts/k6/stress_all.js")
	}
	if !strings.Contains(text, "scripts/k6/endpoint_max.js") {
		t.Fatalf("expected Makefile to reference scripts/k6/endpoint_max.js")
	}
	if !strings.Contains(text, "scripts/k6/run_endpoint_max_all.ps1") {
		t.Fatalf("expected Makefile to reference scripts/k6/run_endpoint_max_all.ps1")
	}
	if !strings.Contains(text, "scripts/k6/run_endpoint_max_all.sh") {
		t.Fatalf("expected Makefile to reference scripts/k6/run_endpoint_max_all.sh")
	}
}

func TestStressAllScriptCoversCoreRouteGroups(t *testing.T) {
	t.Parallel()

	content, err := os.ReadFile("../scripts/k6/stress_all.js")
	if err != nil {
		t.Fatalf("read stress_all.js: %v", err)
	}
	text := string(content)

	markers := []string{
		"/health",
		"/api/v1/auth/login",
		"/api/v1/users/",
		"/api/v1/communities",
		"/api/v1/posts",
		"/api/v1/comments/",
		"/api/v1/messages",
		"/api/v1/notifications",
		"/api/v1/tags",
		"/api/v1/upload",
	}

	for _, marker := range markers {
		if !strings.Contains(text, marker) {
			t.Fatalf("expected stress_all.js to include route marker: %s", marker)
		}
	}
}

func TestMakefileExportsK6ReportsToFiles(t *testing.T) {
	t.Parallel()

	content, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatalf("read Makefile: %v", err)
	}
	text := string(content)

	markers := []string{
		"REPORT_DIR ?= reports/k6",
		"--summary-export=$(REPORT_DIR)/smoke-summary.json",
		"--summary-export=$(REPORT_DIR)/stress-summary.json",
		"--summary-export=$(REPORT_DIR)/stress-all-summary.json",
		"--summary-export=$(REPORT_DIR)/endpoint-max-summary.json",
		"smoke-report.md",
		"stress-report.md",
		"stress-all-report.md",
		"endpoint-max-report.md",
		"go run ./cmd/k6report",
	}
	for _, marker := range markers {
		if !strings.Contains(text, marker) {
			t.Fatalf("expected Makefile marker: %s", marker)
		}
	}
}

func TestStressAllScriptCoversSwaggerOperations(t *testing.T) {
	t.Parallel()

	swaggerBytes, err := os.ReadFile("../docs/swagger.json")
	if err != nil {
		t.Fatalf("read swagger.json: %v", err)
	}

	type swaggerDoc struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	var doc swaggerDoc
	if err := json.Unmarshal(swaggerBytes, &doc); err != nil {
		t.Fatalf("unmarshal swagger.json: %v", err)
	}

	content, err := os.ReadFile("../scripts/k6/stress_all.js")
	if err != nil {
		t.Fatalf("read stress_all.js: %v", err)
	}
	text := string(content)

	covered := map[string]struct{}{}
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`name:\s*'([A-Z]+\s+/[^']+)'`),
		regexp.MustCompile(`endpoint:\s*'([A-Z]+\s+/[^']+)'`),
	}
	for _, re := range patterns {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			if len(m) < 2 {
				continue
			}
			covered[normalizeOperation(m[1])] = struct{}{}
		}
	}

	var missing []string
	for path, methods := range doc.Paths {
		for method := range methods {
			m := strings.ToUpper(method)
			switch m {
			case "GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS", "HEAD":
			default:
				continue
			}

			op := normalizeOperation(fmt.Sprintf("%s /api/v1%s", m, path))
			if _, ok := covered[op]; !ok {
				missing = append(missing, op)
			}
		}
	}

	if len(missing) > 0 {
		sort.Strings(missing)
		t.Fatalf("stress_all.js missing swagger operations:\n%s", strings.Join(missing, "\n"))
	}
}

func normalizeOperation(op string) string {
	s := strings.ToLower(strings.TrimSpace(op))
	rePathParam := regexp.MustCompile(`\{([^}]+)\}`)
	s = rePathParam.ReplaceAllString(s, ":$1")
	reSlashes := regexp.MustCompile(`/+`)
	return reSlashes.ReplaceAllString(s, "/")
}
