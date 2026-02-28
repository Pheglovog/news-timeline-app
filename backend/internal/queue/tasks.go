package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

const (
	// Task types
	TypeSearchTopic   = "search:topic"
	TypeGenerateVideo = "video:generate"
)

// TaskPayload 定义任务负载
type SearchTaskPayload struct {
	Query      string `json:"query"`
	TimelineID string `json:"timelineId"`
}

type VideoTaskPayload struct {
	TimelineID string `json:"timelineId"`
	Template   string `json:"template"`
}

// TaskClient 任务队列客户端
type TaskClient struct {
	client *asynq.Client
}

// NewTaskClient 创建任务客户端
func NewTaskClient(redisClient *redis.Client) *TaskClient {
	// 从 Redis 客户端提取配置
	opts := asynq.RedisClientOpt{
		Addr:     redisClient.Options().Addr,
		Password: redisClient.Options().Password,
		DB:       redisClient.Options().DB,
	}

	return &TaskClient{
		client: asynq.NewClient(opts),
	}
}

// Close 关闭客户端
func (tc *TaskClient) Close() error {
	return tc.client.Close()
}

// EnqueueSearchTask 入队搜索任务
func (tc *TaskClient) EnqueueSearchTask(ctx context.Context, query, timelineID string) (*asynq.TaskInfo, error) {
	payload, err := json.Marshal(SearchTaskPayload{
		Query:      query,
		TimelineID: timelineID,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	task := asynq.NewTask(TypeSearchTopic, payload)
	info, err := tc.client.EnqueueContext(ctx, task,
		asynq.MaxRetry(3),
		asynq.Timeout(10*time.Minute),
		asynq.Queue("default"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to enqueue task: %w", err)
	}

	log.Printf("Enqueued search task: %s, queue: %s", info.ID, info.Queue)
	return info, nil
}

// EnqueueVideoTask 入队视频生成任务
func (tc *TaskClient) EnqueueVideoTask(ctx context.Context, timelineID, template string) (*asynq.TaskInfo, error) {
	payload, err := json.Marshal(VideoTaskPayload{
		TimelineID: timelineID,
		Template:   template,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	task := asynq.NewTask(TypeGenerateVideo, payload)
	info, err := tc.client.EnqueueContext(ctx, task,
		asynq.MaxRetry(2),
		asynq.Timeout(30*time.Minute),
		asynq.Queue("video"),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to enqueue task: %w", err)
	}

	log.Printf("Enqueued video task: %s, queue: %s", info.ID, info.Queue)
	return info, nil
}

// GetTaskInfo 获取任务信息
func (tc *TaskClient) GetTaskInfo(ctx context.Context, taskID string) (*asynq.TaskInfo, error) {
	// Asynq Inspector 用于查询任务状态
	inspector := asynq.NewInspector(
		asynq.RedisClientOpt{
			Addr:     tc.client.(*asynq.Client).(*asynq.Client).(*asynq.Client),
		},
	)
	defer inspector.Close()

	info, err := inspector.GetTaskInfo("default", taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task info: %w", err)
	}

	return info, nil
}
