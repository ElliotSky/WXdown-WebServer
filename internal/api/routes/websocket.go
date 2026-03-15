package routes

import (
	"net/http"
	"wxdown-webserver-v3/internal/websocket"
	"wxdown-webserver-v3/pkg/auth"

	"github.com/gin-gonic/gin"
	gorilla "github.com/gorilla/websocket"
)

var upgrader = gorilla.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许所有来源，生产环境应该检查
	},
}

// SetupWebSocketRoutes 设置WebSocket路由
func SetupWebSocketRoutes(r *gin.Engine, hub *websocket.Hub, jwtMgr *auth.JWTManager) {
	r.GET("/ws", func(c *gin.Context) {
		// 从查询参数获取token
		token := c.Query("token")
		if token == "" {
			// 尝试从Header获取
			authHeader := c.GetHeader("Authorization")
			if authHeader != "" && len(authHeader) > 7 {
				token = authHeader[7:] // 跳过 "Bearer "
			}
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未提供认证token",
			})
			return
		}

		// 验证token
		claims, err := jwtMgr.ValidateToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的token: " + err.Error(),
			})
			return
		}

		// 升级连接
		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "WebSocket升级失败: " + err.Error(),
			})
			return
		}

		// 创建客户端
		client := websocket.NewClient(hub, conn, claims.UserID)
		hub.Register(client)

		// 启动读写协程
		go client.WritePump()
		go client.ReadPump()
	})
}

