package config

import (
	"os"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

func TestLoadRateLimitConfigFromEnv(t *testing.T) {
	t.Setenv("RATE_LIMIT_AUTH_PER_MINUTE", "7")
	t.Setenv("RATE_LIMIT_WRITE_PER_MINUTE", "55")
	t.Setenv("RATE_LIMIT_UPLOAD_PER_MINUTE", "9")
	t.Setenv("RATE_LIMIT_NOTIFICATION_PER_MINUTE", "88")
	t.Setenv("RATE_LIMIT_MESSAGE_SEND_PER_MINUTE", "22")
	t.Setenv("RATE_LIMIT_MESSAGE_FAIL_OPEN_WINDOW_SECONDS", "90")
	t.Setenv("RATE_LIMIT_MESSAGE_FAIL_OPEN_THRESHOLD", "11")
	t.Setenv("RATE_LIMIT_MESSAGE_FAIL_OPEN_WARN_EVERY_N", "3")
	t.Setenv("RATE_LIMIT_MESSAGE_FAIL_CLOSE_HINT", "限流暂不可用")

	oldArgs := os.Args
	t.Cleanup(func() {
		os.Args = oldArgs
		viper.Reset()
	})
	os.Args = []string{oldArgs[0]}
	viper.Reset()

	cfg := Load()

	require.Equal(t, 7, cfg.RateLimit.AuthPerMinute)
	require.Equal(t, 55, cfg.RateLimit.WritePerMinute)
	require.Equal(t, 9, cfg.RateLimit.UploadPerMinute)
	require.Equal(t, 88, cfg.RateLimit.NotificationPerMinute)
	require.Equal(t, 22, cfg.RateLimit.MessageSendPerMinute)
	require.Equal(t, 90, cfg.RateLimit.MessageFailOpenWindowSeconds)
	require.Equal(t, 11, cfg.RateLimit.MessageFailOpenThreshold)
	require.Equal(t, 3, cfg.RateLimit.MessageFailOpenWarnEveryN)
	require.Equal(t, "限流暂不可用", cfg.RateLimit.MessageFailCloseHint)
}
