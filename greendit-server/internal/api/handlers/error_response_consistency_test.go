package handlers

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestHandlersPreferServiceErrorResponse guards against bypassing errx mapping in handlers.
func TestHandlersPreferServiceErrorResponse(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read handlers directory: %v", err)
	}

	var violations []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}

		path := filepath.Clean(name)
		file, err := os.Open(path)
		if err != nil {
			t.Fatalf("open %s: %v", path, err)
		}

		scanner := bufio.NewScanner(file)
		lineNo := 0
		for scanner.Scan() {
			lineNo++
			line := scanner.Text()
			if strings.Contains(line, "dto.SendErrorResponse(") {
				violations = append(violations, path+":"+strconv.Itoa(lineNo))
			}
		}
		_ = file.Close()

		if err := scanner.Err(); err != nil {
			t.Fatalf("scan %s: %v", path, err)
		}
	}

	if len(violations) > 0 {
		t.Fatalf("direct SendErrorResponse usage found in handlers: %s", strings.Join(violations, ", "))
	}
}
