package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type bucket struct {
	tokens     int
	lastRefill time.Time
}

func SimpleRateLimiter(maxTokens int, refillEvery time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		clients = map[string]*bucket{}
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		b, ok := clients[ip]
		if !ok {
			clients[ip] = &bucket{tokens: maxTokens - 1, lastRefill: now}
			mu.Unlock()
			c.Next()
			return
		}

		if now.Sub(b.lastRefill) >= refillEvery {
			b.tokens = maxTokens
			b.lastRefill = now
		}

		if b.tokens <= 0 {
			mu.Unlock()
			c.JSON(http.StatusTooManyRequests, gin.H{"success": false, "error": "too many requests"})
			c.Abort()
			return
		}
		b.tokens--
		mu.Unlock()
		c.Next()
	}
}
