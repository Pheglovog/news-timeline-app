package models

import (
	"time"

	"gorm.io/gorm"
)

// NewsEvent 新闻事件
type NewsEvent struct {
	ID             string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	TimelineID     string         `gorm:"type:uuid;not null;index" json:"timelineId"`
	Title          string         `gorm:"not null" json:"title"`
	Summary        string         `gorm:"type:text" json:"summary"`
	Source         string         `json:"source"`
	URL            string         `json:"url"`
	EventDate      time.Time      `json:"eventDate"`
	Category       string         `json:"category"`
	Sentiment      string         `json:"sentiment"`
	RelatedEventIDs []string       `gorm:"type:text[]" json:"relatedEventIds,omitempty"`
	CreatedAt      time.Time      `json:"createdAt"`
	UpdatedAt      time.Time      `json:"updatedAt"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// Timeline 时间线
type Timeline struct {
	ID        string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Query     string         `gorm:"not null;index" json:"query"`
	Status    string         `gorm:"default:'pending'" json:"status"` // pending, processing, completed, failed
	StartDate time.Time      `json:"startDate"`
	EndDate   time.Time      `json:"endDate"`
	Events    []NewsEvent    `gorm:"foreignKey:TimelineID" json:"events,omitempty"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TopicSummary 话题总结
type TopicSummary struct {
	ID          string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	TimelineID  string         `gorm:"type:uuid;not null;index" json:"timelineId"`
	Overview    string         `gorm:"type:text" json:"overview"`
	KeyPoints   []string       `gorm:"type:text[]" json:"keyPoints"`
	Trends      []string       `gorm:"type:text[]" json:"trends"`
	Sources     []string       `gorm:"type:text[]" json:"sources"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// VideoTask 视频生成任务
type VideoTask struct {
	ID          string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	TimelineID  string         `gorm:"type:uuid;not null;index" json:"timelineId"`
	Template    string         `json:"template"` // timeline, cards, infographic
	Status      string         `gorm:"default:'pending'" json:"status"`
	VideoURL    string         `json:"videoUrl,omitempty"`
	Error       string         `json:"error,omitempty"`
	CreatedAt   time.Time      `json:"createdAt"`
	CompletedAt *time.Time     `json:"completedAt,omitempty"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// SearchTask 搜索任务
type SearchTask struct {
	ID          string         `gorm:"primaryKey;type:uuid;default:gen_random_uuid()" json:"id"`
	Query       string         `gorm:"not null" json:"query"`
	Status      string         `gorm:"default:'pending'" json:"status"`
	TimelineID  string         `json:"timelineId,omitempty"`
	Error       string         `json:"error,omitempty"`
	CreatedAt   time.Time      `json:"createdAt"`
	CompletedAt *time.Time     `json:"completedAt,omitempty"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
