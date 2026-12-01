package repository

import (
	"context"
	"fmt"
	"strconv"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

func (c *concurrencyCache) GetGroupConcurrencyBatch(ctx context.Context, groupIDs []int64) (map[int64]int, error) {
	counts := make(map[int64]int, len(groupIDs))
	for _, id := range groupIDs {
		counts[id] = 0
	}
	if len(counts) == 0 {
		return counts, nil
	}

	now, err := c.redisUnixSeconds(ctx)
	if err != nil {
		return nil, err
	}
	accounts, err := c.rdb.ZRangeArgs(ctx, redis.ZRangeArgs{
		Key:     groupedAccountIndexKey,
		Start:   "(" + strconv.FormatInt(now, 10),
		Stop:    "+inf",
		ByScore: true,
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("read grouped concurrency accounts: %w", err)
	}

	regular := redis.ZRangeArgs{Start: "(" + strconv.FormatInt(now-int64(c.slotTTLSeconds), 10), Stop: "+inf", ByScore: true}
	live := redis.ZRangeArgs{Start: "(" + strconv.FormatInt(now-liveLeaseTTLSeconds, 10), Stop: "+inf", ByScore: true}
	for start := 0; start < len(accounts); start += activeIndexPipelineChunkSize {
		batch := accounts[start:min(start+activeIndexPipelineChunkSize, len(accounts))]
		pipe := c.rdb.Pipeline()
		slots := make([]*redis.StringSliceCmd, 0, len(batch)*2)
		for _, id := range batch {
			regular.Key = accountSlotKeyPrefix + id
			live.Key = liveAccountSlotKeyPrefix + id
			slots = append(slots,
				pipe.ZRangeArgs(ctx, regular),
				pipe.ZRangeArgs(ctx, live),
			)
		}
		if _, err := pipe.Exec(ctx); err != nil {
			return nil, fmt.Errorf("read grouped concurrency slots: %w", err)
		}
		for _, cmd := range slots {
			for _, slot := range cmd.Val() {
				id := service.AccountSlotGroupID(slot)
				if _, wanted := counts[id]; id > 0 && wanted {
					counts[id]++
				}
			}
		}
	}
	return counts, nil
}
