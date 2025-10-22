package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type limiterEntry struct {
	limiter *rate.Limiter
	expires time.Time
}

type RateLimiter struct {
	perMin int
	burst  int
	lock   sync.Mutex
	store  map[string]*limiterEntry
}

func NewRateLimiter(perMin, burst int) *RateLimiter {
	if perMin <= 0 {
		perMin = 60
	}
	if burst <= 0 {
		burst = perMin * 2
	}
	return &RateLimiter{
		perMin: perMin,
		burst:  burst,
		store:  make(map[string]*limiterEntry),
	}
}

func (r *RateLimiter) getLimiter(key string) *rate.Limiter {
	r.lock.Lock()
	defer r.lock.Unlock()
	entry, ok := r.store[key]
	if ok && time.Now().Before(entry.expires) {
		return entry.limiter
	}
	limit := rate.Every(time.Minute / time.Duration(r.perMin))
	lim := rate.NewLimiter(limit, r.burst)
	r.store[key] = &limiterEntry{
		limiter: lim,
		expires: time.Now().Add(10 * time.Minute),
	}
	return lim
}

func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		uid, _ := c.Get("uid")
		if uid == nil {
			c.Next()
			return
		}
		lim := r.getLimiter(uid.(string))
		if !lim.Allow() {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "rate limit exceeded"})
			return
		}
		c.Next()
	}
}
