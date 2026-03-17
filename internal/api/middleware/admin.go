package middleware

import (
	"net/http"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
)

// AdminMiddleware 管理员权限检查中间件
// 必须在AuthMiddleware之后使用
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetRole(c)
		if role != "admin" {
			l := logger.L()
			if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
				l = l.With("rid", rid)
			}
			l.Warn("admin_forbidden", "user_id", GetUserID(c), "role", role, "path", c.Request.URL.Path, "method", c.Request.Method)
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "需要管理员权限",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

