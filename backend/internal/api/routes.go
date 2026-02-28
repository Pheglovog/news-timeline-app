package api

import (
	"net/http"

	"news-timeline-backend/internal/models"
	"news-timeline-backend/internal/queue"
	"news-timeline-backend/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// SetupRoutes 配置所有 API 路由
func SetupRoutes(router *gin.Engine, db *gorm.DB, taskClient *queue.TaskClient) {
	// CORS 配置
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// API 分组
	api := router.Group("/api/v1")
	{
		// 话题相关
		topics := api.Group("/topics")
		{
			topicHandler := services.NewTopicService(db, taskClient)
			topics.POST("/search", topicHandler.SearchTopic)       // 搜索话题
			topics.GET("/:id", topicHandler.GetTopic)              // 获取话题详情
			topics.GET("/:id/events", topicHandler.GetTopicEvents) // 获取事件列表
			topics.GET("/:id/summary", topicHandler.GetSummary)    // 获取总结
		}

		// 视频相关
		videos := api.Group("/videos")
		{
			videoHandler := services.NewVideoService(db, taskClient)
			videos.POST("/generate", videoHandler.GenerateVideo) // 生成视频
			videos.GET("/:id", videoHandler.GetVideoStatus)       // 获取视频状态
			videos.GET("/:id/download", videoHandler.DownloadVideo)
		}

		// 任务状态
		tasks := api.Group("/tasks")
		{
			taskHandler := services.NewTaskService(db)
			tasks.GET("/:id", taskHandler.GetTaskStatus) // 获取任务状态
		}
	}

	// 健康检查
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"service": "news-timeline-api",
		})
	})
}

// CORSMiddleware CORS 中间件
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// ErrorResponse 统一错误响应
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// SuccessResponse 统一成功响应
type SuccessResponse struct {
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}
