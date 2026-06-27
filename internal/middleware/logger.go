package middleware

import (
	"clomery/pkg/logx"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger 日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		statusCode := c.Writer.Status()

		if raw != "" {
			path = path + "?" + raw
		}

		logx.G(c).
			WithFields(map[string]any{
				"status":     statusCode,
				"method":     c.Request.Method,
				"path":       c.FullPath(),
				"url":        path,
				"latency":    latency.Seconds(),
				"client_ip":  c.ClientIP(),
				"user_agent": c.Request.UserAgent(),
			}).
			Info("http request")
	}
}
