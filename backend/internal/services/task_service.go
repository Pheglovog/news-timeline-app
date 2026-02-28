package services

import (
	"net/http"

	"news-timeline-backend/internal/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TaskService 任务服务
type TaskService struct {
	db *gorm.DB
}

// NewTaskService 创建任务服务
func NewTaskService(db *gorm.DB) *TaskService {
	return &TaskService{
		db: db,
	}
}

// TaskStatusResponse 任务状态响应
type TaskStatusResponse struct {
	TaskID     string                 `json:"taskId"`
	Type       string                 `json:"type"`
	Status     string                 `json:"status"`
	TimelineID string                 `json:"timelineId,omitempty"`
	Error      string                 `json:"error,omitempty"`
	CreatedAt  string                 `json:"createdAt"`
	Completed  string                 `json:"completedAt,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// GetTaskStatus 获取任务状态
func (s *TaskService) GetTaskStatus(c *gin.Context) {
	taskID := c.Param("id")

	// 尝试查找搜索任务
	var searchTask models.SearchTask
	if err := s.db.First(&searchTask, "id = ?", taskID).Error; err == nil {
		// 找到搜索任务
		response := TaskStatusResponse{
			TaskID:     searchTask.ID,
			Type:       "search",
			Status:     searchTask.Status,
			TimelineID: searchTask.TimelineID,
			Error:      searchTask.Error,
			CreatedAt:  searchTask.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}

		if searchTask.CompletedAt != nil {
			response.Completed = searchTask.CompletedAt.Format("2006-01-02T15:04:05Z07:00")
		}

		c.JSON(http.StatusOK, gin.H{
			"data": response,
		})
		return
	}

	// 尝试查找视频任务
	var videoTask models.VideoTask
	if err := s.db.First(&videoTask, "id = ?", taskID).Error; err == nil {
		// 找到视频任务
		response := TaskStatusResponse{
			TaskID:     videoTask.ID,
			Type:       "video",
			Status:     videoTask.Status,
			TimelineID: videoTask.TimelineID,
			Error:      videoTask.Error,
			CreatedAt:  videoTask.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			Metadata: map[string]interface{}{
				"template": videoTask.Template,
			},
		}

		if videoTask.CompletedAt != nil {
			response.Completed = videoTask.CompletedAt.Format("2006-01-02T15:04:05Z07:00")
		}

		c.JSON(http.StatusOK, gin.H{
			"data": response,
		})
		return
	}

	// 任务未找到
	c.JSON(http.StatusNotFound, gin.H{
		"error":   "Task not found",
		"message": "The specified task does not exist",
	})
}

// GetAllTasks 获取所有任务（可选功能）
func (s *TaskService) GetAllTasks(c *gin.Context) {
	// 获取查询参数
	timelineID := c.Query("timelineId")
	taskType := c.Query("type")
	status := c.Query("status")

	var searchTasks []models.SearchTask
	var videoTasks []models.VideoTask

	// 构建查询
	searchQuery := s.db.Model(&models.SearchTask{})
	videoQuery := s.db.Model(&models.VideoTask{})

	if timelineID != "" {
		searchQuery = searchQuery.Where("timeline_id = ?", timelineID)
		videoQuery = videoQuery.Where("timeline_id = ?", timelineID)
	}

	if status != "" {
		searchQuery = searchQuery.Where("status = ?", status)
		videoQuery = videoQuery.Where("status = ?", status)
	}

	// 查询搜索任务
	if taskType == "" || taskType == "search" {
		searchQuery.Order("created_at DESC").Limit(50).Find(&searchTasks)
	}

	// 查询视频任务
	if taskType == "" || taskType == "video" {
		videoQuery.Order("created_at DESC").Limit(50).Find(&videoTasks)
	}

	c.JSON(http.StatusOK, gin.H{
		"data": gin.H{
			"searchTasks": searchTasks,
			"videoTasks":  videoTasks,
		},
	})
}
