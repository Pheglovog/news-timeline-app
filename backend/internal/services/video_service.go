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

// VideoService 视频服务
type VideoService struct {
	db         *gorm.DB
	taskClient *queue.TaskClient
}

// NewVideoService 创建视频服务
func NewVideoService(db *gorm.DB, taskClient *queue.TaskClient) *VideoService {
	return &VideoService{
		db:         db,
		taskClient: taskClient,
	}
}

// GenerateVideoRequest 生成视频请求
type GenerateVideoRequest struct {
	TimelineID string `json:"timelineId" binding:"required"`
	Template   string `json:"template"` // timeline, cards, infographic
}

// GenerateVideo 生成视频
func (s *VideoService) GenerateVideo(c *gin.Context) {
	var req GenerateVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"message": err.Error(),
		})
		return
	}

	// 验证时间线存在
	var timeline models.Timeline
	if err := s.db.First(&timeline, "id = ?", req.TimelineID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Timeline not found",
				"message": "The specified timeline does not exist",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database error",
			"message": err.Error(),
		})
		return
	}

	// 检查时间线状态
	if timeline.Status != "completed" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Timeline not ready",
			"message": "Timeline must be completed before generating video",
			"currentStatus": timeline.Status,
		})
		return
	}

	// 设置默认模板
	template := req.Template
	if template == "" {
		template = "timeline"
	}

	// 创建视频任务
	videoTask := models.VideoTask{
		ID:         uuid.New().String(),
		TimelineID: req.TimelineID,
		Template:   template,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}

	if err := s.db.Create(&videoTask).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create video task",
			"message": err.Error(),
		})
		return
	}

	// 异步入队视频生成任务
	ctx := context.Background()
	taskInfo, err := s.taskClient.EnqueueVideoTask(ctx, req.TimelineID, template)
	if err != nil {
		c.JSON(http.StatusAccepted, gin.H{
			"taskId":  videoTask.ID,
			"warning": "Task created but queue error: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"taskId":  videoTask.ID,
		"queueId": taskInfo.ID,
		"message": "Video generation task enqueued successfully",
	})
}

// GetVideoStatus 获取视频状态
func (s *VideoService) GetVideoStatus(c *gin.Context) {
	videoID := c.Param("id")

	var videoTask models.VideoTask
	if err := s.db.First(&videoTask, "id = ?", videoID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Video task not found",
				"message": "The specified video task does not exist",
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
		"data": videoTask,
	})
}

// DownloadVideo 下载视频
func (s *VideoService) DownloadVideo(c *gin.Context) {
	videoID := c.Param("id")

	var videoTask models.VideoTask
	if err := s.db.First(&videoTask, "id = ?", videoID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{
				"error":   "Video task not found",
				"message": "The specified video task does not exist",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Database error",
			"message": err.Error(),
		})
		return
	}

	// 检查视频是否完成
	if videoTask.Status != "completed" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Video not ready",
			"message": "Video generation is not completed yet",
			"status":  videoTask.Status,
		})
		return
	}

	// 检查视频URL是否存在
	if videoTask.VideoURL == "" {
		c.JSON(http.StatusNotFound, gin.H{
			"error":   "Video URL not available",
			"message": "Video file has not been uploaded yet",
		})
		return
	}

	// 返回视频URL（实际实现中可能需要签名URL或重定向）
	c.JSON(http.StatusOK, gin.H{
		"downloadUrl": videoTask.VideoURL,
		"message":     "Video ready for download",
	})
}
