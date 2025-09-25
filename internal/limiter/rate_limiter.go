package limiter

import (
	"fmt"
	"strconv"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

type RateLimiter struct {
	mc       *memcache.Client
	limit    int
	interval time.Duration
}

func NewRateLimiter(mc *memcache.Client, limit int, interval time.Duration) *RateLimiter {
	return &RateLimiter{mc: mc, limit: limit, interval: interval}
}

func (r *RateLimiter) Allow(userID int64) (bool, error) {
	key := fmt.Sprintf("rate:%d", userID)

	// Попробуем инкрементировать ключ
	_, err := r.mc.Increment(key, 1)
	if err == memcache.ErrCacheMiss {
		// Ключа нет: создаём со значениеи 1
		return true, r.mc.Set(&memcache.Item{
			Key:        key,
			Value:      []byte("1"),
			Expiration: int32(r.interval.Seconds()),
		})
	}
	if err != nil {
		return false, err
	}

	item, err := r.mc.Get(key)
	if err != nil {
		return false, err
	}

	val, err := strconv.Atoi(string(item.Value))
	if err != nil {
		return false, fmt.Errorf("failed to parse counter value: %w", err)
	}

	if val > r.limit {
		return false, nil
	}

	return true, nil
}
