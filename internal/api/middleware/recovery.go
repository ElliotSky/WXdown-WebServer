package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"log/slog"
	"wxdown-webserver-v3/pkg/logger"
)

// RecoveryMiddleware 错误恢复中间件
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		rid := logger.RequestIDFromContext(c.Request.Context())
		l := logger.L()
		if rid != "" {
			l = l.With(slog.String("rid", rid))
		}
		l.Error("panic_recovered",
			"panic", recovered,
			"path", c.Request.URL.Path,
			"method", c.Request.Method,
			"stack", string(debug.Stack()),
		)

		c.JSON(http.StatusInternalServerError, gin.H{
			"code":    500,
			"message": "服务器内部错误",
		})
		c.Abort()
	})
}

