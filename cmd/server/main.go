package main

import (
	"context"
	"fmt"
	"log"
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

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化数据库
	db, err := repository.InitDB(cfg)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer repository.CloseDB()

	// 初始化默认管理员（如果不存在）
	if err := initDefaultAdmin(db, cfg); err != nil {
		log.Printf("初始化默认管理员失败: %v", err)
	}

	// 创建Gin引擎
	r := gin.New()

	// 中间件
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
		log.Printf("服务器启动在 %s", addr)
		log.Printf("运行模式: %s", cfg.Server.Mode)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("正在关闭服务器...")

	// 优雅关闭任务队列
	if taskQueue != nil {
		log.Println("正在停止任务队列...")
		taskQueue.Stop()
		log.Println("任务队列已停止")
	}

	// 优雅关闭HTTP服务器
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("服务器强制关闭: %v", err)
	}

	log.Println("服务器已关闭")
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

