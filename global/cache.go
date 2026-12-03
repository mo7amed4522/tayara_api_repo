package global

import (
	"github.com/mo7amed4522/tayara_api/utils/cache"
	"github.com/redis/go-redis/v9"
)

func InitCache(maxCostMB int, metricsEnabled bool) error {
	if maxCostMB <= 0 {
		maxCostMB = 100 // default 100MB
	}
	maxCost := int64(maxCostMB) << 20 // convert MB to bytes
	return cache.Init(maxCost, metricsEnabled)
}
func SetCacheRedisClient(client redis.UniversalClient) {
	cache.SetRedisClient(client)
}
