package routes

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"wxdown-webserver-v3/config"
	"wxdown-webserver-v3/internal/api/handlers"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/internal/service/download"
	"wxdown-webserver-v3/internal/service/task"
	"wxdown-webserver-v3/internal/service/user"
	"wxdown-webserver-v3/internal/websocket"
	"wxdown-webserver-v3/pkg/auth"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupAPIRoutes 设置API路由，返回任务队列以便优雅关闭
func SetupAPIRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config, hub *websocket.Hub) (*websocket.Hub, *task.TaskQueue) {
	// 初始化依赖
	jwtMgr := auth.NewJWTManager(
		cfg.JWT.Secret,
		cfg.JWT.ExpiresIn,
		cfg.JWT.RefreshExpiresIn,
	)

	// Repository
	userRepo := repository.NewUserRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// Service
	userService := user.NewUserService(userRepo, jwtMgr)
	passwordResetRepo := repository.NewPasswordResetRequestRepository(db)
	passwordResetService := user.NewPasswordResetService(passwordResetRepo)
	downloadService := download.NewDownloadService(cfg, articleRepo, taskRepo)
	taskQueue := task.NewTaskQueue(cfg, taskRepo, userRepo, downloadService, hub)
	
	// 启动任务队列
	taskQueue.Start()

	// Converter Service
	converterService := download.NewConverterService(cfg, articleRepo, taskRepo, hub)

	// Handlers
	authHandler := handlers.NewAuthHandler(userService, passwordResetService)
	userHandler := handlers.NewUserHandler(userService, passwordResetRepo)
	articleHandler := handlers.NewArticleHandler(articleRepo)
	taskHandler := handlers.NewTaskHandler(taskRepo)
	downloadHandler := handlers.NewDownloadHandler(taskQueue, articleRepo, taskRepo)
	convertHandler := handlers.NewConvertHandler(converterService)

	// API路由组
	api := r.Group("/api/v1")
	{
		// 认证相关（不需要认证）
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
			auth.POST("/register", authHandler.Register)
			auth.POST("/forgot-password", authHandler.ForgotPassword)
		}

		// 需要认证的路由
		api.Use(middleware.AuthMiddleware(jwtMgr))
		{
			// 用户信息
			api.GET("/auth/userinfo", authHandler.GetUserInfo)

			// 用户管理（需要管理员权限）
			users := api.Group("/users")
			users.Use(middleware.AdminMiddleware())
			{
				users.GET("", userHandler.GetUsers)
				users.POST("", userHandler.CreateUser)
				users.PUT("/:id", userHandler.UpdateUser)
				users.POST("/:id/reset-password", userHandler.ResetPassword)
				users.DELETE("/:id", userHandler.DeleteUser)
				users.GET("/password-reset-requests", userHandler.GetPasswordResetRequests)
			}

			// 文章相关
			articles := api.Group("/articles")
			{
				articles.GET("", articleHandler.GetArticles)
				articles.GET("/folders", articleHandler.GetFolders)
				articles.GET("/:id", articleHandler.GetArticle)
				articles.GET("/:id/preview", articleHandler.PreviewArticle)
				articles.GET("/:id/assets/*filepath", articleHandler.PreviewArticleAsset)
				articles.POST("/:id/archive", articleHandler.ArchiveArticle)
				articles.POST("/:id/unarchive", articleHandler.UnarchiveArticle)
				articles.DELETE("/:id", articleHandler.DeleteArticle)
				articles.POST("/:id/convert", convertHandler.ConvertArticle)
			}

			// 任务相关
			tasks := api.Group("/tasks")
			{
				tasks.GET("", taskHandler.GetTasks)
				tasks.GET("/:id", taskHandler.GetTask)
				tasks.DELETE("/:id", taskHandler.DeleteTask)
			}

			// 下载相关
			downloads := api.Group("/articles")
			{
				downloads.POST("/download", downloadHandler.DownloadArticle)
				downloads.POST("/batch-download", downloadHandler.BatchDownload)
			}
		}
	}

	// 健康检查（不需要认证）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// 提供静态文件服务：/wx/ 路径用于访问下载的文章文件
	// 这是PDF转换和浏览器访问文章所必需的
	// 允许来自 127.0.0.1 的本地请求（用于 wkhtmltopdf 等工具）
	r.Any("/wx/*path", func(c *gin.Context) {
		// 获取路径参数（Gin会自动解码URL编码）
		// 对于 /wx/*path 路由，c.Param("path") 返回的是 * 匹配的部分
		// 例如：/wx/adminer/folder/file.html -> c.Param("path") = "adminer/folder/file.html"
		requestPath := c.Param("path")
		// 去掉可能的前导斜杠
		requestPath = strings.TrimPrefix(requestPath, "/")
		if requestPath == "" {
			c.String(http.StatusBadRequest, "Invalid path")
			return
		}
		
		// URL解码（Gin应该已经自动解码，但使用PathUnescape确保正确解码）
		decodedPath, err := url.PathUnescape(requestPath)
		if err == nil {
			requestPath = decodedPath
		}
		
		// 构建实际文件路径：rootPath/requestPath
		actualPath := filepath.Join(cfg.Storage.RootPath, requestPath)
		actualPath = filepath.Clean(actualPath)
		
		// 安全检查：确保路径在根目录下
		absActualPath, err := filepath.Abs(actualPath)
		if err != nil {
			c.String(http.StatusInternalServerError, fmt.Sprintf("Path error: %v", err))
			return
		}
		absRootPath, err := filepath.Abs(cfg.Storage.RootPath)
		if err != nil {
			c.String(http.StatusInternalServerError, fmt.Sprintf("Root path error: %v", err))
			return
		}
		
		// 检查路径是否在根目录下
		if !strings.HasPrefix(absActualPath, absRootPath) {
			c.String(http.StatusForbidden, fmt.Sprintf("Access denied: path %s is outside root %s", absActualPath, absRootPath))
			return
		}
		
		// 检查文件是否存在
		if _, err := os.Stat(actualPath); os.IsNotExist(err) {
			c.String(http.StatusNotFound, fmt.Sprintf("File not found: %s", actualPath))
			return
		}
		
		// 提供文件服务
		c.File(actualPath)
	})

	// 兼容微信公众号统计接口（不需要认证）
	// 这些接口是微信公众号文章中的 JavaScript 代码会调用的统计接口
	// 返回成功响应避免 404 错误
	r.Any("/mp/*path", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"ok": true,
		})
	})
	r.Any("/report/*path", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"ok": true,
		})
	})
	r.Any("/voice/*path", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"ok": true,
		})
	})

	// WebSocket路由
	if cfg.WebSocket.Enable && hub != nil {
		SetupWebSocketRoutes(r, hub, jwtMgr)
	}

	// 路由启动信息（一次性，用于部署排障；不影响任何交互逻辑）
	logger.L().Info("routes_ready",
		"api_prefix", "/api/v1",
		"admin_group", "/api/v1/users",
		"static_mount", "/wx/*path",
		"static_root", cfg.Storage.RootPath,
		"ws_enabled", cfg.WebSocket.Enable && hub != nil,
		"ws_path", "/ws",
	)

	return hub, taskQueue
}

