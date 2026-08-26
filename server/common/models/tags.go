package models

import (
	"time"

	"gorm.io/gorm"
)

// Tags 视频标签表，用于分类管理。
type Tags struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	TagName   string         `gorm:"unique;size:32;not null" json:"tagName"`
	Status    int            `gorm:"default:1" json:"status"` // 1:启用 0:禁用
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
