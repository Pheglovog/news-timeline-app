package main

import (
	"log"
	"news-timeline-backend/internal/api"
	"news-timeline-backend/internal/config"
	"news-timeline-backend/internal/queue"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化 Redis
	redisClient := config.InitRedis(cfg)

	// 初始化任务队列
	taskClient := queue.NewTaskClient(redisClient)
	defer taskClient.Close()

	// 初始化数据库
	db := config.InitDB(cfg)

	// 设置 Gin
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// CORS 中间件
	router.Use(api.CORSMiddleware())

	// API 路由
	api.SetupRoutes(router, db, taskClient)

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
