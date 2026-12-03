package utils

import (
	"context"
	"time"

	"github.com/mo7amed4522/tayara_api/global"
)

var lockFallbackLocker = &KeyLocker{}

func TryLock(ctx context.Context, key string, ttl time.Duration) (release func(), ok bool) {
	if global.GVA_REDIS == nil {
		lockFallbackLocker.Lock(key)
		return func() { lockFallbackLocker.Unlock(key) }, true
	}
	lockKey := "tayara:lock:" + key
	ok, err := global.GVA_REDIS.SetNX(ctx, lockKey, 1, ttl).Result()
	if err != nil || !ok {
		return nil, false
	}
	return func() { _ = global.GVA_REDIS.Del(context.Background(), lockKey).Err() }, true
}
