package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"news-timeline-backend/internal/config"
	"news-timeline-backend/internal/models"
	"news-timeline-backend/internal/queue"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hibiken/asynq"
	"gorm.io/gorm"
)

// Worker 处理异步任务
type Worker struct {
	db     *gorm.DB
	client *asynq.Client
	cfg    *config.Config
}

func main() {
	// 加载配置
	cfg := config.Load()

	// 初始化数据库
	db := config.InitDB(cfg)

	// 初始化 Redis
	redisClient := config.InitRedis(cfg)
	taskClient := queue.NewTaskClient(redisClient)
	defer taskClient.Close()

	// 创建 Worker
	worker := &Worker{
		db:     db,
		client: taskClient.client,
		cfg:    cfg,
	}

	// 创建 Asynq Server
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     cfg.RedisAddr,
			Password: cfg.RedisPassword,
			DB:       cfg.RedisDB,
		},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"default": 6,
				"video":   3,
				"low":     1,
			},
			ErrorHandler: asynq.ErrorHandlerFunc(func(ctx context.Context, task *asynq.Task, err error) {
				log.Printf("Error processing task %s: %v", task.Type(), err)
			}),
		},
	)

	// 注册任务处理器
	mux := asynq.NewServeMux()
	mux.HandleFunc(queue.TypeSearchTopic, worker.HandleSearchTask)
	mux.HandleFunc(queue.TypeGenerateVideo, worker.HandleVideoTask)

	// 优雅关闭
	go func() {
		sigchan := make(chan os.Signal, 1)
		signal.Notify(sigchan, syscall.SIGINT, syscall.SIGTERM)
		<-sigchan

		log.Println("Shutting down worker...")
		srv.Stop()
		srv.Shutdown()
	}()

	// 启动 worker
	log.Println("Starting worker server...")
	if err := srv.Run(mux); err != nil {
		log.Fatal("Failed to run worker:", err)
	}
}

// HandleSearchTask 处理搜索任务
func (w *Worker) HandleSearchTask(ctx context.Context, t *asynq.Task) error {
	// 解析任务负载
	var payload queue.SearchTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	log.Printf("Processing search task for query: %s", payload.Query)

	// 更新任务状态为 processing
	if err := w.db.Model(&models.SearchTask{}).
		Where("id = ?", payload.TimelineID).
		Update("status", "processing").Error; err != nil {
		log.Printf("Failed to update task status: %v", err)
	}

	// TODO: 调用 Agent 服务进行搜索
	// 这里应该调用 Python Agent 的 HTTP API 或使用 gRPC
	// 示例:
	// agentResponse, err := callAgentService(payload.Query)
	// if err != nil {
	//     return w.handleTaskError(payload.TimelineID, err)
	// }

	// 模拟处理时间（实际应该调用 Agent）
	time.Sleep(2 * time.Second)

	// 模拟创建一些事件（实际应该来自 Agent）
	events := []models.NewsEvent{
		{
			ID:         generateUUID(),
			TimelineID: payload.TimelineID,
			Title:      "示例事件 1",
			Summary:    "这是从搜索结果中提取的事件摘要",
			Source:     "示例新闻源",
			URL:        "https://example.com/news/1",
			EventDate:  time.Now(),
			Category:   "Technology",
			Sentiment:  "neutral",
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		},
	}

	// 保存事件到数据库
	if err := w.db.Create(&events).Error; err != nil {
		return w.handleTaskError(payload.TimelineID, err)
	}

	// 更新时间线状态为完成
	now := time.Now()
	if err := w.db.Model(&models.Timeline{}).
		Where("id = ?", payload.TimelineID).
		Updates(map[string]interface{}{
			"status":     "completed",
			"updated_at": now,
		}).Error; err != nil {
		return fmt.Errorf("failed to update timeline: %w", err)
	}

	// 更新搜索任务状态
	if err := w.db.Model(&models.SearchTask{}).
		Where("timeline_id = ?", payload.TimelineID).
		Updates(map[string]interface{}{
			"status":       "completed",
			"completed_at": now,
		}).Error; err != nil {
		return fmt.Errorf("failed to update search task: %w", err)
	}

	log.Printf("Search task completed for timeline: %s", payload.TimelineID)
	return nil
}

// HandleVideoTask 处理视频生成任务
func (w *Worker) HandleVideoTask(ctx context.Context, t *asynq.Task) error {
	var payload queue.VideoTaskPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("failed to unmarshal payload: %w", err)
	}

	log.Printf("Processing video task for timeline: %s", payload.TimelineID)

	// 获取视频任务
	var videoTask models.VideoTask
	if err := w.db.First(&videoTask, "timeline_id = ? AND template = ?",
		payload.TimelineID, payload.Template).Error; err != nil {
		return fmt.Errorf("video task not found: %w", err)
	}

	// 更新状态为 processing
	if err := w.db.Model(&videoTask).Update("status", "processing").Error; err != nil {
		return fmt.Errorf("failed to update video task: %w", err)
	}

	// TODO: 调用 Remition 服务生成视频
	// 示例:
	// videoURL, err := callRemotionService(payload.TimelineID, payload.Template)
	// if err != nil {
	//     return w.handleVideoError(videoTask.ID, err)
	// }

	// 模拟视频生成时间
	time.Sleep(5 * time.Second)

	// 模拟视频 URL（实际应该来自 Remotion）
	videoURL := fmt.Sprintf("https://storage.example.com/videos/%s.mp4", videoTask.ID)

	// 更新视频任务为完成
	now := time.Now()
	if err := w.db.Model(&videoTask).Updates(map[string]interface{}{
		"status":       "completed",
		"video_url":    videoURL,
		"completed_at": now,
	}).Error; err != nil {
		return fmt.Errorf("failed to update video task: %w", err)
	}

	log.Printf("Video task completed: %s", videoTask.ID)
	return nil
}

// handleTaskError 处理任务错误
func (w *Worker) handleTaskError(timelineID string, err error) error {
	// 更新时间线状态为失败
	w.db.Model(&models.Timeline{}).Where("id = ?", timelineID).Updates(map[string]interface{}{
		"status":     "failed",
		"updated_at": time.Now(),
	})

	// 更新搜索任务错误信息
	w.db.Model(&models.SearchTask{}).Where("timeline_id = ?", timelineID).Updates(map[string]interface{}{
		"status": "failed",
		"error":  err.Error(),
	})

	return err
}

// generateUUID 生成 UUID
func generateUUID() string {
	// 简化版本，实际应该使用 github.com/google/uuid
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
