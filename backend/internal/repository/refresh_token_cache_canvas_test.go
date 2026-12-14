package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestCanvasSourceFamilyRevokedWithAllUserSessions(t *testing.T) {
	server := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: server.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewRefreshTokenCache(client)
	ctx := context.Background()
	data := &service.RefreshTokenData{UserID: 17, FamilyID: "canvas-source", ExpiresAt: time.Now().Add(time.Hour)}
	require.NoError(t, cache.StoreRefreshToken(ctx, "hash", data, time.Hour))
	require.NoError(t, cache.AddToUserTokenSet(ctx, 17, "hash", time.Hour))
	require.NoError(t, cache.AddToFamilyTokenSet(ctx, "canvas-source", "hash", time.Hour))

	require.NoError(t, cache.DeleteUserRefreshTokens(ctx, 17))
	_, err := cache.GetRefreshToken(ctx, "hash")
	require.ErrorIs(t, err, service.ErrRefreshTokenNotFound)
	hashes, err := cache.GetFamilyTokenHashes(ctx, "canvas-source")
	require.NoError(t, err)
	require.Empty(t, hashes)
}
