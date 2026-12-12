package middleware

import (
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/model/common/response"
	"github.com/mo7amed4522/tayara_api/utils"
)

type supportLimiter struct {
	mu      sync.Mutex
	buckets map[string]*window
}
type window struct {
	count int
	reset time.Time
}

var supportLimits = &supportLimiter{buckets: map[string]*window{}}

func SupportRateLimit(bucket string, limit int, duration time.Duration) gin.HandlerFunc {
	if limit <= 0 || duration <= 0 {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		var actor string
		if p, ok := utils.GetPrincipal(c); ok {
			switch p.Type {
			case utils.PrincipalCustomer:
				actor = strconv.FormatUint(uint64(p.ID), 10)
			case utils.PrincipalSystemAdmin:
				actor = "s" + strconv.FormatUint(uint64(p.ID), 10)
			}
		}
		if actor == "" {
			actor = "ip:" + c.ClientIP()
		}
		key := bucket + ":" + actor
		if !supportLimits.allow(key, limit, duration) {
			response.FailWithError(response.WithCode(429, "too many requests"), c)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (l *supportLimiter) allow(key string, limit int, duration time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.buckets) > 4096 {
		for k, w := range l.buckets {
			if now.After(w.reset) {
				delete(l.buckets, k)
			}
		}
	}
	w, ok := l.buckets[key]
	if !ok || now.After(w.reset) {
		l.buckets[key] = &window{count: 1, reset: now.Add(duration)}
		return true
	}
	if w.count >= limit {
		return false
	}
	w.count++
	return true
}
