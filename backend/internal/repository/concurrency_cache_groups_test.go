package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/ctxkey"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestGroupedConcurrencyCountsEachSlotOnlyInItsRequestGroup(t *testing.T) {
	redisServer := miniredis.RunT(t)
	now := time.Now().Truncate(time.Second)
	redisServer.SetTime(now)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	cache := NewConcurrencyCache(client, 2, 120)
	concurrency := service.NewConcurrencyService(cache)
	live, ok := cache.(service.LiveConcurrencyCache)
	require.True(t, ok)
	ctx := context.Background()

	const sharedAccount int64 = 10
	groupOne := service.WithConcurrencyGroupID(ctx, 1)
	// Routing can switch to a child group while both groups share this account.
	groupOne = context.WithValue(groupOne, ctxkey.Group, &service.Group{ID: 2})
	first, err := concurrency.AcquireAccountSlot(groupOne, sharedAccount, 4)
	require.NoError(t, err)
	require.True(t, first.Acquired)
	second, err := concurrency.AcquireAccountSlot(service.WithConcurrencyGroupID(ctx, 2), sharedAccount, 4)
	require.NoError(t, err)
	require.True(t, second.Acquired)
	legacy, err := cache.AcquireAccountSlot(ctx, sharedAccount, 4, "legacy-untagged")
	require.NoError(t, err)
	require.True(t, legacy)
	lease, err := live.AcquireLiveLease(ctx, sharedAccount, 4, 20, 2, 30, "live-lease:2", false)
	require.NoError(t, err)
	require.True(t, lease)
	rejected, err := concurrency.AcquireAccountSlot(service.WithConcurrencyGroupID(ctx, 3), sharedAccount, 4)
	require.NoError(t, err)
	require.False(t, rejected.Acquired)

	assertGroups := func(first, second int) {
		t.Helper()
		counts, err := concurrency.GetGroupConcurrencyBatch(ctx, []int64{1, 2, 3})
		require.NoError(t, err)
		require.Equal(t, map[int64]int{1: first, 2: second, 3: 0}, counts)
	}
	assertGroups(1, 2)
	scoped, err := concurrency.GetGroupConcurrencyBatch(ctx, []int64{1})
	require.NoError(t, err)
	require.Equal(t, map[int64]int{1: 1}, scoped)
	total, err := cache.GetAccountConcurrency(ctx, sharedAccount)
	require.NoError(t, err)
	require.Equal(t, 4, total)

	first.ReleaseFunc()
	assertGroups(0, 2)
	redisServer.SetTime(now.Add(50 * time.Second))
	refreshed, err := live.RefreshLiveLease(ctx, sharedAccount, 20, 30, "live-lease:2")
	require.NoError(t, err)
	require.True(t, refreshed)
	redisServer.SetTime(now.Add(111 * time.Second))
	assertGroups(0, 1)
	redisServer.SetTime(now.Add(121 * time.Second))
	assertGroups(0, 0)
	require.NoError(t, cache.CleanupExpiredAccountSlotKeys(ctx))
	require.Zero(t, client.ZCard(ctx, groupedAccountIndexKey).Val())
}
