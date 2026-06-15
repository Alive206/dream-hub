package model

import "time"

type DreamTask struct {
	ID             string     `gorm:"column:id;primaryKey;size:64"`
	DreamID        string     `gorm:"column:dream_id;size:64;not null;index:idx_dream_tasks_dream"`
	UserID         string     `gorm:"column:user_id;size:64;not null;index:idx_dream_tasks_user"`
	ImageStatus    string     `gorm:"column:image_status;size:32;not null;default:pending;index:idx_dream_tasks_status,priority:1"`
	AnalysisStatus string     `gorm:"column:analysis_status;size:32;not null;default:pending;index:idx_dream_tasks_status,priority:2"`
	RetryCount     int        `gorm:"column:retry_count;not null;default:0"`
	ErrorCode      string     `gorm:"column:error_code;size:64"`
	ErrorMessage   string     `gorm:"column:error_message;size:1024"`
	StartedAt      time.Time  `gorm:"column:started_at;not null"`
	FinishedAt     *time.Time `gorm:"column:finished_at"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (DreamTask) TableName() string {
	return "dream_tasks"
}
