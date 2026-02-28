package services

import (
	"context"
	"net/http"
	"time"

	"news-timeline-backend/internal/models"
	"news-timeline-backend/internal/queue"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TopicService 话题服务
type TopicService struct {
	db         *gorm.DB
	taskClient *queue.TaskClient
}

// NewTopicService 创建话题服务
func NewTopicService(db *gorm.DB, taskClient *queue.TaskClient) *TopicService {
	return &TopicService{
		db:         db,
		taskClient: taskClient,
	}
}

// SearchTopicRequest 搜索请求
type SearchTopicRequest struct {
	Query string `json:"query" binding:"required"`
}

// SearchTopic 搜索话题（创建新的时间线）
func (s *TopicService) SearchTopic(c *gin.Context) {
	var req SearchTopicRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// 创建时间线
	timeline := models.Timeline{
		ID:        uuid.New().String(),
		Query:     req.Query,
		Status:    "pending",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.db.Create(&timeline).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create timeline",
			"message": err.Error(),
		})
		return
	}

	// 创建搜索任务
	searchTask := models.SearchTask{
		ID:        uuid.New().String(),
		Query:     req.Query,
		Status:    "pending",
		TimelineID: timeline.ID,
		CreatedAt: time.Now(),
	}

	if err := s.db.Create(&searchTask).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create search task",
			"message": err.Error(),
		})
		return
	}

	// 异步入队搜索任务
	ctx := context.Background()
	taskInfo, err := s.taskClient.EnqueueSearchTask(ctx, req.Query, timeline.ID)
	if err != nil {
		// 记录错误但仍然返回成功，因为任务已创建
		c.JSON(http.StatusAccepted, gin.H{
			"timelineId": timeline.ID,
			"taskId":     searchTask.ID,
			"warning":    "Task created but queue error: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"timelineId": timeline.ID,
		"taskId":     searchTask.ID,
		"queueId":    taskInfo.ID,
		"message":    "Search task enqueued successfully",
	})
}

// GetTopic 获取话题详情（时间线）
func (s *TopicService) GetTopic(c *gin.Context) {
	timelineID := c.Param("id")

	var timeline models.Timeline
	if err := s.db.Preload("Events").First(&timeline, "id = ?", timelineID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Timeline not found",
				"message": "The requested timeline does not exist",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": timeline,
	})
}

// GetTopicEvents 获取话题的所有事件
func (s *TopicService) GetTopicEvents(c *gin.Context) {
	timelineID := c.Param("id")

	var events []models.NewsEvent
	if err := s.db.Where("timeline_id = ?", timelineID).
		Order("event_date DESC").
		Find(&events).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to fetch events",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  events,
		"count": len(events),
	})
}

// GetSummary 获取话题总结
func (s *TopicService) GetSummary(c *gin.Context) {
	timelineID := c.Param("id")

	var summary models.TopicSummary
	if err := s.db.Where("timeline_id = ?", timelineID).First(&summary).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Summary not found",
				"message": "Summary has not been generated yet",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database error",
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": summary,
	})
}
