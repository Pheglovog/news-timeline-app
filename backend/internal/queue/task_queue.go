package queue

import (
	"encoding/json"
	"log"

	"github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
)

type TaskClient struct {
	client *asynq.Client
}

func NewTaskClient(redisClient *redis.Client) *TaskClient {
	opt := asynq.RedisClientOpt{
		Addr: redisClient.Options().Addr,
	}

	client := asynq.NewClient(opt)

	return &TaskClient{client: client}
}

func (tc *TaskClient) EnqueueTask(taskType string, payload []byte) error {
	task := asynq.NewTask(taskType, payload)
	
	info, err := tc.client.Enqueue(task)
	if err != nil {
		return err
	}

	log.Printf("Enqueued task: id=%s type=%s", info.ID, info.Type)
	return nil
}

func (tc *TaskClient) Close() error {
	return tc.client.Close()
}

// TaskHandler 任务处理器
type TaskHandler struct {
	db *gorm.DB
}

func NewTaskHandler(db *gorm.DB) *TaskHandler {
	return &TaskHandler{db: db}
}

// HandleSearchTopic 处理搜索任务
func (h *TaskHandler) HandleSearchTask(ctx context.Context, t *asynq.Task) error {
	var payload struct {
		TaskID string `json:"taskId"`
		Query  string `json:"query"`
	}

	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return err
	}

	log.Printf("Processing search task: %s", payload.TaskID)

	// 调用 Python Agent API
	// TODO: 实现 Agent 调用逻辑

	return nil
}
