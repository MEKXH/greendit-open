package message

import (
	"context"
	"testing"

	"greendit-server/internal/infra/cache"
	cachemocks "greendit-server/internal/infra/cache/mocks"
	"greendit-server/internal/ports"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type pushProviderStub struct {
	sendFn      func(ctx context.Context, userID uint, msg ports.PushMessage) bool
	isOnlineFn  func(ctx context.Context, userID uint) bool
	onlineUsers func(ctx context.Context) []uint
}

func (s *pushProviderStub) SendToUserWithContext(ctx context.Context, userID uint, msg ports.PushMessage) bool {
	return s.sendFn(ctx, userID, msg)
}
func (s *pushProviderStub) IsUserOnlineWithContext(ctx context.Context, userID uint) bool {
	return s.isOnlineFn(ctx, userID)
}
func (s *pushProviderStub) GetOnlineUsersWithContext(ctx context.Context) []uint {
	return s.onlineUsers(ctx)
}

func TestOnlineStatusAndReadTypingHelpers(t *testing.T) {
	cacheSvc := cachemocks.NewMockCacheService(t)
	push := &pushProviderStub{
		sendFn: func(ctx context.Context, userID uint, msg ports.PushMessage) bool {
			return true
		},
		isOnlineFn: func(ctx context.Context, userID uint) bool { return userID == 1 },
		onlineUsers: func(ctx context.Context) []uint {
			return []uint{1, 2}
		},
	}
	svc := NewService(nil, push, cacheSvc, nil).(*service)
	ctx := context.Background()

	onlineKey := cache.NewCacheKeyBuilder("greendit").GetMessageUserOnlineKey(1)
	cacheSvc.EXPECT().Set(mock.Anything, onlineKey, true, mock.Anything).Return(nil)
	cacheSvc.EXPECT().Delete(mock.Anything, onlineKey).Return(nil)

	require.NoError(t, svc.HandleUserOnline(ctx, 1))
	require.NoError(t, svc.HandleUserOffline(ctx, 1))
	require.Equal(t, []uint{1, 2}, svc.GetOnlineUsers(ctx))
	require.True(t, svc.IsUserOnline(ctx, 1))
	require.False(t, svc.IsUserOnline(ctx, 3))

	require.NoError(t, svc.SendReadReceipt(ctx, 10, 2, 1))
	require.NoError(t, svc.NotifyTypingStatus(ctx, 1, 2, true))
	require.NoError(t, svc.NotifyOnlineStatus(ctx, 1, true))
}
