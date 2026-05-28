package middleware

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/aku/mobile-airbnb/backend/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis_rate/v10"
	"github.com/redis/go-redis/v9"
)

// TrafficRateLimiter memakai Redis saat tersedia, fallback ke in-memory.
func TrafficRateLimiter(cfg config.Config) gin.HandlerFunc {
	if cfg.RedisURL == "" {
		return SimpleRateLimiter(cfg.RateLimitPerMin, time.Minute)
	}

	opts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		opts = &redis.Options{Addr: cfg.RedisURL}
	}
	rdb := redis.NewClient(opts)
	limiter := redis_rate.NewLimiter(rdb)

	return func(c *gin.Context) {
		key := "rate_limit:" + c.ClientIP()
		res, err := limiter.Allow(context.Background(), key, redis_rate.PerMinute(cfg.RateLimitPerMin))
		if err != nil {
			// Jika Redis error, jangan memblokir total traffic.
			c.Next()
			return
		}
		if res.Allowed <= 0 {
			c.JSON(http.StatusTooManyRequests, gin.H{"success": false, "error": "too many requests"})
			c.Abort()
			return
		}
		c.Writer.Header().Set("X-RateLimit-Remaining", intToString(res.Remaining))
		c.Next()
	}
}

func intToString(v int) string {
	return strconv.Itoa(v)
}
