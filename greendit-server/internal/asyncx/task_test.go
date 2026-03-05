package asyncx

import (
	"context"
	"errors"
	"testing"
	"time"
)

type testContextKey string

func TestDeriveTaskContext_PreservesValuesAndDeadline(t *testing.T) {
	parent := context.WithValue(context.Background(), testContextKey("request_id"), "req-123")

	ctx, cancel := DeriveTaskContext(parent, 80*time.Millisecond)
	defer cancel()

	got := ctx.Value(testContextKey("request_id"))
	if got != "req-123" {
		t.Fatalf("expected propagated value req-123, got %v", got)
	}

	if _, ok := ctx.Deadline(); !ok {
		t.Fatalf("expected derived context to have deadline")
	}
}

func TestLaunch_NotCanceledWithParent(t *testing.T) {
	parent, cancelParent := context.WithCancel(context.Background())
	done := make(chan error, 1)

	Launch(parent, "test.parent_cancel", 120*time.Millisecond, func(ctx context.Context) error {
		cancelParent()

		select {
		case <-ctx.Done():
			done <- errors.New("derived context should not be canceled by parent")
		case <-time.After(20 * time.Millisecond):
			done <- nil
		}
		return nil
	})

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timeout waiting async task completion")
	}
}

func TestLaunch_ContextTimeout(t *testing.T) {
	done := make(chan error, 1)

	Launch(context.Background(), "test.timeout", 30*time.Millisecond, func(ctx context.Context) error {
		<-ctx.Done()
		done <- ctx.Err()
		return nil
	})

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected deadline exceeded, got %v", err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timeout waiting async task completion")
	}
}

func TestLaunch_RecoversPanic(t *testing.T) {
	Launch(context.Background(), "test.panic", 50*time.Millisecond, func(ctx context.Context) error {
		panic("boom")
	})

	time.Sleep(20 * time.Millisecond)
}

func TestLaunch_TaskReturnsError(t *testing.T) {
	done := make(chan struct{}, 1)
	Launch(context.Background(), "test.error", 50*time.Millisecond, func(ctx context.Context) error {
		done <- struct{}{}
		return errors.New("expected")
	})

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timeout waiting async task completion")
	}
}
