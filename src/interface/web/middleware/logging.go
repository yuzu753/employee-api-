package middleware

import (
	"github.com/gin-gonic/gin"
	"log/slog"
	"time"
)

type LoggingMiddleware gin.HandlerFunc

func NewLoggingMiddleware(l *slog.Logger) LoggingMiddleware {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		l.Info("http",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"latency_ms", time.Since(start).Milliseconds(),
		)
	}
}