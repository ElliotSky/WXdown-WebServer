package middleware

import (
	"net/http"
	"wxdown-webserver-v3/pkg/auth"
	"wxdown-webserver-v3/pkg/logger"
	"wxdown-webserver-v3/internal/api/response"

	"github.com/gin-gonic/gin"
)

const (
	UserIDKey   = "user_id"
	UsernameKey = "username"
	RoleKey     = "role"
)

// AuthMiddleware JWT认证中间件
func AuthMiddleware(jwtMgr *auth.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := logger.L()
		if rid := logger.RequestIDFromContext(c.Request.Context()); rid != "" {
			l = l.With("rid", rid)
		}

		// 从Header获取token
		tokenString := auth.ExtractTokenFromHeader(c.GetHeader("Authorization"))
		
		// 如果Header中没有token，尝试从URL参数获取（用于iframe预览）
		if tokenString == "" {
			tokenString = c.Query("token")
		}
		
		if tokenString == "" {
			l.Warn("auth_missing_token", "path", c.Request.URL.Path, "method", c.Request.Method)
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未提供认证token",
			})
			c.Abort()
			return
		}

		// 验证token
		claims, err := jwtMgr.ValidateToken(tokenString)
		if err != nil {
			l.Warn("auth_invalid_token", "path", c.Request.URL.Path, "method", c.Request.Method, "err", err)
			response.Error(c, http.StatusUnauthorized, "无效的token", "auth_invalid_token", err)
			c.Abort()
			return
		}

		// 将用户信息存入Context
		c.Set(UserIDKey, claims.UserID)
		c.Set(UsernameKey, claims.Username)
		c.Set(RoleKey, claims.Role)

		c.Next()
	}
}

// GetUserID 从Context获取用户ID
func GetUserID(c *gin.Context) uint {
	if userID, exists := c.Get(UserIDKey); exists {
		if id, ok := userID.(uint); ok {
			return id
		}
	}
	return 0
}

// GetUsername 从Context获取用户名
func GetUsername(c *gin.Context) string {
	if username, exists := c.Get(UsernameKey); exists {
		if name, ok := username.(string); ok {
			return name
		}
	}
	return ""
}

// GetRole 从Context获取用户角色
func GetRole(c *gin.Context) string {
	if role, exists := c.Get(RoleKey); exists {
		if r, ok := role.(string); ok {
			return r
		}
	}
	return ""
}

