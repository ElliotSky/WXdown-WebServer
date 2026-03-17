package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"wxdown-webserver-v3/pkg/logger"
)

// Error 返回对外安全的错误响应，并把完整错误写入日志。
// - **不把 err.Error() 暴露给客户端**
// - 响应体附带 rid（同时响应头也有 X-Request-ID）
func Error(c *gin.Context, status int, publicMessage string, op string, err error, kv ...any) {
	if c == nil {
		return
	}
	ctx := c.Request.Context()

	rid := logger.RequestIDFromContext(ctx)
	l := logger.WithOp(ctx, op,
		append([]any{"path", c.Request.URL.Path, "method", c.Request.Method}, kv...)...,
	)
	if err != nil {
		kv = append(kv, "err", err)
	}

	if status >= http.StatusInternalServerError {
		if err != nil {
			l.Error("request_failed", "err", err)
		} else {
			l.Error("request_failed")
		}
	} else {
		if err != nil {
			l.Warn("request_rejected", "err", err)
		} else {
			l.Warn("request_rejected")
		}
	}

	body := gin.H{
		"code":    status,
		"message": publicMessage,
	}
	if rid != "" {
		body["rid"] = rid
	}
	c.JSON(status, body)
}

