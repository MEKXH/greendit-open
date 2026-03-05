package repository

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTrackRateLimitFailOpen_ThresholdAndWindowReset(t *testing.T) {
	repo := &messageRepository{
		rateLimitFailOpenWindow:    time.Minute,
		rateLimitFailOpenThreshold: 20,
	}
	base := time.Date(2026, 2, 16, 10, 0, 0, 0, time.UTC)

	for i := 1; i <= repo.rateLimitFailOpenThreshold; i++ {
		count, failClose := repo.trackRateLimitFailOpen(base.Add(10 * time.Second))
		require.Equal(t, i, count)
		require.False(t, failClose)
	}

	count, failClose := repo.trackRateLimitFailOpen(base.Add(20 * time.Second))
	require.Equal(t, repo.rateLimitFailOpenThreshold+1, count)
	require.True(t, failClose)

	count, failClose = repo.trackRateLimitFailOpen(base.Add(10*time.Second + repo.rateLimitFailOpenWindow + time.Second))
	require.Equal(t, 1, count)
	require.False(t, failClose)
}

func TestResetRateLimitFailOpen(t *testing.T) {
	repo := &messageRepository{
		rateLimitFailOpenWindow:    time.Minute,
		rateLimitFailOpenThreshold: 20,
	}
	base := time.Date(2026, 2, 16, 10, 0, 0, 0, time.UTC)

	repo.trackRateLimitFailOpen(base)
	repo.trackRateLimitFailOpen(base.Add(5 * time.Second))
	repo.resetRateLimitFailOpen()

	count, failClose := repo.trackRateLimitFailOpen(base.Add(10 * time.Second))
	require.Equal(t, 1, count)
	require.False(t, failClose)
}

func TestValidateSendFrequency_DisabledBypassesLimiter(t *testing.T) {
	repo := &messageRepository{rateLimitEnabled: false}

	require.NotPanics(t, func() {
		err := repo.validateSendFrequency(context.Background(), 1)
		require.NoError(t, err)
	})
}
