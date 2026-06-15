package model

import (
	"time"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type DreamRecord struct {
	ID           string         `gorm:"column:id;primaryKey;size:64"`
	UserID       string         `gorm:"column:user_id;size:64;not null;index:idx_dream_records_user_created,priority:1"`
	Title        string         `gorm:"column:title;size:128;not null"`
	Content      string         `gorm:"column:content;type:text;not null"`
	EmotionTags  datatypes.JSON `gorm:"column:emotion_tags;type:json"`
	SceneTags    datatypes.JSON `gorm:"column:scene_tags;type:json"`
	ImageURL     string         `gorm:"column:image_url;size:512"`
	AnalysisJSON datatypes.JSON `gorm:"column:analysis_json;type:json"`
	Status       string         `gorm:"column:status;size:32;not null;default:processing;index:idx_dream_records_status"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;index"`
	CreatedAt    time.Time      `gorm:"column:created_at;index:idx_dream_records_user_created,priority:2"`
	UpdatedAt    time.Time      `gorm:"column:updated_at"`
}

func (DreamRecord) TableName() string {
	return "dream_records"
}
