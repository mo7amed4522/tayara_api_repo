package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	systemService "github.com/mo7amed4522/tayara_api/service/system"
)

type ipWindow struct {
	count int
	start time.Time
}

type ipLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	clients  map[string]*ipWindow
	stop     chan struct{}
	stopOnce sync.Once
}

func newIPLimiter(limit int, window time.Duration) *ipLimiter {
	l := &ipLimiter{
		limit:   limit,
		window:  window,
		clients: make(map[string]*ipWindow),
		stop:    make(chan struct{}),
	}
	go l.sweep()
	return l
}

func (l *ipLimiter) Allow(ip string) bool {
	if ip == "" {
		ip = "unknown"
	}
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	w, ok := l.clients[ip]
	if !ok || now.Sub(w.start) >= l.window {
		l.clients[ip] = &ipWindow{count: 1, start: now}
		return true
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	return true
}

func (l *ipLimiter) sweep() {
	t := time.NewTicker(l.window)
	defer t.Stop()
	for {
		select {
		case <-l.stop:
			return
		case <-t.C:
			cutoff := time.Now().Add(-l.window)
			l.mu.Lock()
			for ip, w := range l.clients {
				if w.start.Before(cutoff) {
					delete(l.clients, ip)
				}
			}
			l.mu.Unlock()
		}
	}
}

func (l *ipLimiter) Close() {
	l.stopOnce.Do(func() { close(l.stop) })
}

const (
	authLimit  = 10
	authWindow = time.Minute
)

var authLimiter = newIPLimiter(authLimit, authWindow)

func AuthRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isAuthPath(c.Request.URL.Path) {
			if !authLimiter.Allow(c.ClientIP()) {
				c.AbortWithStatusJSON(429, gin.H{
					"code": 429,
					"msg":  "too many authentication attempts, please retry later",
				})
				return
			}
		}
		c.Next()
	}
}

const (
	adminRegisterLimit  = 5
	adminRegisterWindow = time.Hour
)

var adminRegisterLimiter = newIPLimiter(adminRegisterLimit, adminRegisterWindow)

func AdminRegisterLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		limiter := adminRegisterLimiter
		if limiter == nil {
			auditRejectedRegistration(c)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{
				"code": http.StatusServiceUnavailable,
				"msg":  "registration temporarily unavailable, please retry later",
			})
			return
		}
		if !limiter.Allow(c.ClientIP()) {
			auditRejectedRegistration(c)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"code": http.StatusTooManyRequests,
				"msg":  "too many registration attempts, please retry later",
			})
			return
		}
		c.Next()
	}
}

func auditRejectedRegistration(c *gin.Context) {
	systemService.AccountAuditServiceApp.Record(systemService.AccountAuditEvent{
		Actor:         systemService.AccountAuditActorSuperAdminKey,
		Action:        systemService.AccountAuditActionAdminRegistrationCreate,
		Outcome:       systemService.AccountAuditOutcomeFailure,
		FailureReason: systemService.AccountAuditReasonRateLimited,
		RequestIP:     c.ClientIP(),
		RequestID:     c.GetHeader("X-Request-ID"),
	})
}

func isAuthPath(path string) bool {
	for _, s := range []string{"/login", "/register", "/firebase-login"} {
		if strings.HasSuffix(path, s) {
			return true
		}
	}
	return false
}
