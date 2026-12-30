package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/dgraph-io/ristretto"
	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/sync/singleflight"
)

// MultiLevel 实现 L2 (Ristretto 本地内存) + L3 (Redis) + singleflight 防缓存击穿
type MultiLevel struct {
	l2         *ristretto.Cache
	l3         *goredis.Client
	sf         singleflight.Group
	defaultTTL time.Duration
}

func NewMultiLevel(maxCost int64, defaultTTL time.Duration, rdb *goredis.Client) (*MultiLevel, error) {
	if maxCost <= 0 {
		maxCost = 64 * 1024 * 1024
	}
	l2, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: 1e5,
		MaxCost:     maxCost,
		BufferItems: 64,
	})
	if err != nil {
		return nil, fmt.Errorf("init ristretto cache: %w", err)
	}
	return &MultiLevel{
		l2:         l2,
		l3:         rdb,
		defaultTTL: defaultTTL,
	}, nil
}

func (m *MultiLevel) Close() {
	if m != nil && m.l2 != nil {
		m.l2.Close()
	}
}

// GetOrLoad 先查 L2，再查 L3，未命中则通过 singleflight 合并回源 DB
func GetOrLoad[T any](
	ctx context.Context,
	m *MultiLevel,
	key string,
	l2TTL time.Duration,
	l3TTL time.Duration,
	loader func(context.Context) (T, error),
) (T, error) {
	var zero T
	if m == nil {
		return loader(ctx)
	}

	// 1. L2 本地内存命中
	if raw, ok := m.l2.Get(key); ok {
		if b, ok := raw.([]byte); ok {
			var v T
			if err := json.Unmarshal(b, &v); err == nil {
				return v, nil
			}
		}
	}

	// 2. L3 Redis 命中
	if m.l3 != nil {
		if b, err := m.l3.Get(ctx, key).Bytes(); err == nil {
			var v T
			if unmarshalErr := json.Unmarshal(b, &v); unmarshalErr == nil {
				m.l2.SetWithTTL(key, b, int64(len(b)), l2TTL)
				return v, nil
			}
		} else if !errors.Is(err, goredis.Nil) {
			// Redis 异常时降级继续走 singleflight 回源
		}
	}

	// 3. singleflight 防缓存击穿
	ch, err, _ := m.sf.Do(key, func() (any, error) {
		val, loadErr := loader(ctx)
		if loadErr != nil {
			return zero, loadErr
		}
		if b, marshalErr := json.Marshal(val); marshalErr == nil {
			if l2TTL <= 0 {
				l2TTL = m.defaultTTL
			}
			m.l2.SetWithTTL(key, b, int64(len(b)), l2TTL)
			if m.l3 != nil && l3TTL > 0 {
				_ = m.l3.Set(context.Background(), key, b, l3TTL).Err()
			}
		}
		return val, nil
	})
	if err != nil {
		return zero, err
	}
	res, ok := ch.(T)
	if !ok {
		return zero, fmt.Errorf("cache type assertion failed for key %s", key)
	}
	return res, nil
}

// Delete 清除指定 key 的 L2 与 L3 缓存
func (m *MultiLevel) Delete(ctx context.Context, keys ...string) {
	if m == nil {
		return
	}
	for _, k := range keys {
		m.l2.Del(k)
	}
	if m.l3 != nil && len(keys) > 0 {
		_ = m.l3.Del(ctx, keys...).Err()
	}
}

// BumpNamespace 通过递增版本号使分页列表类缓存 O(1) 失效，避免 Redis KEYS 阻塞
func (m *MultiLevel) GetNamespaceVersion(ctx context.Context, ns string) int64 {
	if m == nil || m.l3 == nil {
		return 1
	}
	v, err := m.l3.Get(ctx, "ver:"+ns).Int64()
	if err != nil || v <= 0 {
		return 1
	}
	return v
}

func (m *MultiLevel) BumpNamespace(ctx context.Context, ns string) {
	if m == nil || m.l3 == nil {
		return
	}
	_, _ = m.l3.Incr(ctx, "ver:"+ns).Result()
}
