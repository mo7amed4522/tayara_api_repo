package cache

import (
	"time"
)

// CacheEntry represents a cached item with metadata.
type CacheEntry struct {
	Key        string      // Cache key
	Value      interface{} // Cached value
	Cost       int64       // Estimated memory cost of the cached value
	ExpiresAt  time.Time   // Expiration time of the cache entry
	AccessTime time.Time   // Last access time of the cache entry
	Version    int64       // Version number for cache entry updates
}

// CacheStats holds detailed cache statistics for monitoring.
type CacheStats struct {
	Name          string        // Name of the cache
	HitCount      int64         // Number of cache hits
	MissCount     int64         // Number of cache misses
	LoadCount     int64         // Number of cache loads
	EvictionCount int64         // Number of cache evictions
	TotalLoadTime time.Duration // Total time spent loading cache entries
	Size          int           // Current number of items in the cache
	Cost          int64         // Total memory cost of cached items
}

// GetCacheStats is a wrapper for getting detailed cache stats.
func GetCacheStats() *Stats {
	return GetStats()
}
