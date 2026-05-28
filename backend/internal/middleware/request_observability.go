package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const requestIDKey = "request_id"

// RequestContext menambahkan request_id dan log ringkas per request.
func RequestContext(serviceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader("X-Request-Id")
		if reqID == "" {
			reqID = uuid.NewString()
		}
		c.Set(requestIDKey, reqID)
		c.Writer.Header().Set("X-Request-Id", reqID)

		start := time.Now()
		c.Next()

		log.Printf(
			`service=%s request_id=%s method=%s path=%s status=%d latency_ms=%d client_ip=%s`,
			serviceName,
			reqID,
			c.Request.Method,
			c.FullPath(),
			c.Writer.Status(),
			time.Since(start).Milliseconds(),
			c.ClientIP(),
		)
	}
}
