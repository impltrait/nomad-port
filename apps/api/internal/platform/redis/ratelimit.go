package redis

import (
	"context"
	"fmt"
	"strconv"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// slidingWindowLua 使用 ZSET 实现精确滑动窗口限流（原子执行）
var slidingWindowLua = goredis.NewScript(`
local key = KEYS[1]
local now = tonumber(ARGV[1])
local window_ms = tonumber(ARGV[2])
local limit = tonumber(ARGV[3])
local member = ARGV[4]

redis.call('ZREMRANGEBYSCORE', key, '-inf', now - window_ms)
local count = redis.call('ZCARD', key)
if count >= limit then
    return {0, count}
end
redis.call('ZADD', key, now, member)
redis.call('PEXPIRE', key, window_ms)
return {1, count + 1}
`)

type RateLimiter struct {
	rdb *goredis.Client
}

func NewRateLimiter(rdb *goredis.Client) *RateLimiter {
	return &RateLimiter{rdb: rdb}
}

func (rl *RateLimiter) Allow(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, current int64, err error) {
	if rl == nil || rl.rdb == nil {
		return true, 0, nil
	}
	nowMs := time.Now().UnixMilli()
	member := fmt.Sprintf("%d-%d", nowMs, time.Now().UnixNano())
	res, err := slidingWindowLua.Run(ctx, rl.rdb, []string{key},
		strconv.FormatInt(nowMs, 10),
		strconv.FormatInt(window.Milliseconds(), 10),
		strconv.Itoa(limit),
		member,
	).Slice()
	if err != nil {
		return true, 0, err // fail-open 避免 Redis 短暂抖动拖垮核心读流量
	}
	okVal, _ := res[0].(int64)
	cntVal, _ := res[1].(int64)
	return okVal == 1, cntVal, nil
}
