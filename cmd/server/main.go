package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"wxdown-webserver-v3/config"
	"wxdown-webserver-v3/internal/api/middleware"
	"wxdown-webserver-v3/internal/api/routes"
	"wxdown-webserver-v3/internal/repository"
	"wxdown-webserver-v3/internal/service/task"
	"wxdown-webserver-v3/internal/service/user"
	"wxdown-webserver-v3/internal/websocket"
	"wxdown-webserver-v3/pkg/auth"
	"wxdown-webserver-v3/pkg/logger"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("")
	if err != nil {
		// logger 尚未初始化：直接输出到控制台（stderr）
		_, _ = fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化日志（尽量早）
	closeLog, err := logger.Init(cfg.Log, cfg.Server.Mode)
	if err != nil {
		// logger 尚未初始化成功：直接输出到控制台（stderr）
		_, _ = fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer closeLog()

	// 初始化数据库
	db, err := repository.InitDB(cfg)
	if err != nil {
		logger.L().Error("init_db_failed", "err", err)
		os.Exit(1)
	}
	defer repository.CloseDB()

	// 初始化默认管理员（如果不存在）
	if err := initDefaultAdmin(db, cfg); err != nil {
		logger.WithOp(context.Background(), "init_default_admin_failed").Warn("初始化默认管理员失败", "err", err)
	}

	// 创建Gin引擎
	r := gin.New()

	// 中间件
	r.Use(logger.RequestIDMiddleware())
	r.Use(middleware.RecoveryMiddleware())
	r.Use(middleware.LoggingMiddleware())
	r.Use(middleware.CORSMiddleware(cfg))

	// 创建WebSocket Hub
	var hub *websocket.Hub
	if cfg.WebSocket.Enable {
		hub = websocket.NewHub()
		go hub.Run()
	}

	// 设置API路由
	var taskQueue *task.TaskQueue
	hub, taskQueue = setupRoutes(r, db, cfg, hub)

	// 创建HTTP服务器
	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 启动服务器（在goroutine中）
	go func() {
		logger.L().Info("server_start", "addr", addr, "mode", cfg.Server.Mode)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.L().Error("server_listen_failed", "err", err)
			os.Exit(1)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.L().Info("server_shutdown_begin")

	// 优雅关闭任务队列
	if taskQueue != nil {
		logger.L().Info("task_queue_stop_begin")
		taskQueue.Stop()
		logger.L().Info("task_queue_stopped")
	}

	// 优雅关闭HTTP服务器
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.L().Error("server_shutdown_forced", "err", err)
		os.Exit(1)
	}

	logger.L().Info("server_shutdown_done")
}

// setupRoutes 设置路由
func setupRoutes(r *gin.Engine, db *gorm.DB, cfg *config.Config, hub *websocket.Hub) (*websocket.Hub, *task.TaskQueue) {
	return routes.SetupAPIRoutes(r, db, cfg, hub)
}

// initDefaultAdmin 初始化默认管理员
func initDefaultAdmin(db *gorm.DB, cfg *config.Config) error {
	userRepo := repository.NewUserRepository(db)
	
	// 检查管理员是否已存在
	if userRepo.Exists(cfg.Admin.DefaultUsername) {
		return nil
	}

	// 创建默认管理员
	userService := user.NewUserService(
		userRepo,
		auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.ExpiresIn, cfg.JWT.RefreshExpiresIn),
	)

	_, err := userService.Register(
		cfg.Admin.DefaultUsername,
		cfg.Admin.DefaultPassword,
		"",
	)
	if err != nil {
		return err
	}

	// 设置为管理员角色
	adminUser, err := userRepo.GetByUsername(cfg.Admin.DefaultUsername)
	if err != nil {
		return err
	}
	adminUser.Role = "admin"
	return userRepo.Update(adminUser)
}

