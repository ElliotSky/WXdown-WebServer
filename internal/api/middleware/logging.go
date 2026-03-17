package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"wxdown-webserver-v3/pkg/logger"
)

// LoggingMiddleware 日志中间件
func LoggingMiddleware() gin.HandlerFunc {
	// 仅记录关键访问日志，避免事无巨细。
	return logger.AccessLogMiddleware(1200 * time.Millisecond)
}

