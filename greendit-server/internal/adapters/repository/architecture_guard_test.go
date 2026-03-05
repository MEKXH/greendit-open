package repository

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestRepositoryAvoidsInfraConsumers prevents adapters from binding to concrete infra consumers.
func TestRepositoryAvoidsInfraConsumers(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read repository directory: %v", err)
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

		file, err := os.Open(filepath.Clean(name))
		if err != nil {
			t.Fatalf("open %s: %v", name, err)
		}

		scanner := bufio.NewScanner(file)
		lineNo := 0
		for scanner.Scan() {
			lineNo++
			line := scanner.Text()
			if strings.Contains(line, "internal/websocket") ||
				strings.Contains(line, "*ws.Manager") ||
				strings.Contains(line, "ConsumeMessages(") {
				violations = append(violations, name+":"+strconv.Itoa(lineNo))
			}
		}
		_ = file.Close()

		if err := scanner.Err(); err != nil {
			t.Fatalf("scan %s: %v", name, err)
		}
	}

	if len(violations) > 0 {
		t.Fatalf("forbidden infra consumer/dependency found in repository adapters: %s", strings.Join(violations, ", "))
	}
}

// TestNotificationRepositoryAvoidsPushQueuePublishing enforces push event orchestration outside repository.
func TestNotificationRepositoryAvoidsPushQueuePublishing(t *testing.T) {
	const targetFile = "notification_gorm.go"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatalf("open %s: %v", targetFile, err)
	}
	defer file.Close()

	var violations []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.Contains(line, "notification.push") || strings.Contains(line, "queueService queue.QueueService") {
			violations = append(violations, targetFile+":"+strconv.Itoa(lineNo))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan %s: %v", targetFile, err)
	}

	if len(violations) > 0 {
		slices.Sort(violations)
		t.Fatalf("forbidden notification push publishing found in repository: %s", strings.Join(violations, ", "))
	}
}

// TestCommentRepositoryAvoidsNotificationQueuePublishing keeps notification queue publishing out of comment repository.
// Note: bot mention queue publishing (system.bot_mentions) is allowed.
func TestCommentRepositoryAvoidsNotificationQueuePublishing(t *testing.T) {
	const targetFile = "comment_gorm.go"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatalf("open %s: %v", targetFile, err)
	}
	defer file.Close()

	var violations []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.Contains(line, "system.notifications") ||
			strings.Contains(line, "queue.NewQueueMessage(") {
			violations = append(violations, targetFile+":"+strconv.Itoa(lineNo))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan %s: %v", targetFile, err)
	}

	if len(violations) > 0 {
		slices.Sort(violations)
		t.Fatalf("forbidden notification queue publishing found in comment repository: %s", strings.Join(violations, ", "))
	}
}

// TestCommunityRepositoryAvoidsStatsQueuePublishing keeps stats queue publishing out of community repository.
func TestCommunityRepositoryAvoidsStatsQueuePublishing(t *testing.T) {
	const targetFile = "community_gorm.go"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatalf("open %s: %v", targetFile, err)
	}
	defer file.Close()

	var violations []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.Contains(line, "queueService queue.QueueService") ||
			strings.Contains(line, "community.stats") ||
			strings.Contains(line, "queue.NewQueueMessage(") {
			violations = append(violations, targetFile+":"+strconv.Itoa(lineNo))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan %s: %v", targetFile, err)
	}

	if len(violations) > 0 {
		slices.Sort(violations)
		t.Fatalf("forbidden stats queue publishing found in community repository: %s", strings.Join(violations, ", "))
	}
}

// TestPostRepositoryAvoidsQueuePublishing keeps queue publishing out of post repository.
func TestPostRepositoryAvoidsQueuePublishing(t *testing.T) {
	const targetFile = "post_gorm.go"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatalf("open %s: %v", targetFile, err)
	}
	defer file.Close()

	var violations []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.Contains(line, "queueService queue.QueueService") ||
			strings.Contains(line, "post.cleanup") ||
			strings.Contains(line, "community.stats") ||
			strings.Contains(line, "queue.NewQueueMessage(") {
			violations = append(violations, targetFile+":"+strconv.Itoa(lineNo))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan %s: %v", targetFile, err)
	}

	if len(violations) > 0 {
		slices.Sort(violations)
		t.Fatalf("forbidden queue publishing found in post repository: %s", strings.Join(violations, ", "))
	}
}

// TestVoteRepositoryAvoidsQueuePublishing keeps queue publishing out of vote repository.
func TestVoteRepositoryAvoidsQueuePublishing(t *testing.T) {
	const targetFile = "vote_gorm.go"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatalf("open %s: %v", targetFile, err)
	}
	defer file.Close()

	var violations []string
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if strings.Contains(line, "queueService queue.QueueService") ||
			strings.Contains(line, "user.karma") ||
			strings.Contains(line, "system.notifications") ||
			strings.Contains(line, "queue.NewQueueMessage(") {
			violations = append(violations, targetFile+":"+strconv.Itoa(lineNo))
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("scan %s: %v", targetFile, err)
	}

	if len(violations) > 0 {
		slices.Sort(violations)
		t.Fatalf("forbidden queue publishing found in vote repository: %s", strings.Join(violations, ", "))
	}
}
