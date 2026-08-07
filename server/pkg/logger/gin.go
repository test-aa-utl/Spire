package logger

import (
	"time"

	"github.com/gin-gonic/gin"
)

// GinLogger 返回 Gin 请求日志中间件，替代 gin.Logger()。
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		rawQuery := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		query := ""
		if rawQuery != "" {
			query = "?" + rawQuery
		}

		attrs := []any{
			"status", status,
			"method", c.Request.Method,
			"path", path + query,
			"latency", latency.String(),
			"ip", c.ClientIP(),
		}

		switch {
		case len(c.Errors) > 0:
			attrs = append(attrs, "errors", c.Errors.String())
			Error("请求处理异常", attrs...)
		case status >= 500:
			Error("请求完成", attrs...)
		case status >= 400:
			Warn("请求完成", attrs...)
		default:
			Info("请求完成", attrs...)
		}
	}
}

// GinRecovery 返回 Gin panic 恢复中间件，替代 gin.Recovery()。
func GinRecovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				Error("捕获到 panic",
					"error", err,
					"method", c.Request.Method,
					"path", c.Request.URL.Path,
					"ip", c.ClientIP(),
				)
				c.AbortWithStatus(500)
			}
		}()
		c.Next()
	}
}
