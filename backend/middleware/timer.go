package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// Timer 记录每个请求的处理耗时
func Timer() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("请求完成",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"cost", time.Since(start).String(),
		)
	}
}
