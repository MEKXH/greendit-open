package guardrails

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestHandlerAvoidsUnsafeUserIDAssertion(t *testing.T) {
	violations := scanForPattern(t,
		filepath.Join("..", "api", "handlers"),
		regexp.MustCompile(`Get\s*\(\s*"user_id"\s*\)\s*\.\s*\(\s*uint\s*\)`),
	)
	if len(violations) > 0 {
		t.Fatalf("forbidden user_id unsafe assertion found in handlers: %s", strings.Join(violations, ", "))
	}
}

func TestRequestPathAvoidsBareContextBackground(t *testing.T) {
	targets := []string{
		filepath.Join("..", "api", "handlers"),
		filepath.Join("..", "app"),
		filepath.Join("..", "adapters", "repository"),
	}
	pattern := regexp.MustCompile(`context\s*\.\s*Background\s*\(`)

	var violations []string
	for _, target := range targets {
		violations = append(violations, scanForPattern(t, target, pattern)...)
	}
	if len(violations) > 0 {
		slices.Sort(violations)
		t.Fatalf("forbidden bare context.Background found in request path files: %s", strings.Join(violations, ", "))
	}
}

func scanForPattern(t *testing.T, root string, pattern *regexp.Regexp) []string {
	t.Helper()

	var violations []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}

		file, err := os.Open(filepath.Clean(path))
		if err != nil {
			return err
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lineNo := 0
		for scanner.Scan() {
			lineNo++
			line := scanner.Text()
			if pattern.MatchString(line) {
				violations = append(violations, path+":"+strconv.Itoa(lineNo))
			}
		}
		return scanner.Err()
	})
	if err != nil {
		t.Fatalf("scan %s failed: %v", root, err)
	}

	slices.Sort(violations)
	return violations
}
