package models

import (
	"time"

	"gorm.io/gorm"
)

type Video struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"index;not null" json:"user_id"`
	TagID       uint           `gorm:"index;not null;default:0" json:"tag_id"`
	Tag         Tags           `gorm:"-" json:"tag,omitempty"`
	Title       string         `gorm:"size:200;not null" json:"title"`
	Description string         `gorm:"size:1000" json:"description"`
	FileName    string         `gorm:"size:255;not null" json:"file_name"`
	FilePath    string         `gorm:"size:500;not null" json:"file_path"`
	FileSize    int64          `gorm:"not null" json:"file_size"`
	MimeType    string         `gorm:"size:100;not null" json:"mime_type"`
	Duration    float64        `gorm:"default:0" json:"duration"`
	Width       int            `gorm:"default:0" json:"width"`
	Height      int            `gorm:"default:0" json:"height"`
	Status      int            `gorm:"default:0" json:"status"` // 0:处理中 1:就绪 2:失败
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}
