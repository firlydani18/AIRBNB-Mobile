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

// SimpleRateLimiter membatasi jumlah request per IP dalam interval tertentu.
func SimpleRateLimiter(maxTokens int, refillEvery time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		clients = map[string]*bucket{}
	)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		// Inisialisasi bucket pertama kali untuk IP ini.
		b, ok := clients[ip]
		if !ok {
			clients[ip] = &bucket{tokens: maxTokens - 1, lastRefill: now}
			mu.Unlock()
			c.Next()
			return
		}

		// Refill token jika periode refill sudah terlewati.
		if now.Sub(b.lastRefill) >= refillEvery {
			b.tokens = maxTokens
			b.lastRefill = now
		}

		// Tolak request ketika token habis.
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
