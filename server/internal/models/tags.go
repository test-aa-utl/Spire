package models

import (
	"time"

	"gorm.io/gorm"
)

// Tags 视频标签表，用于分类管理。
//
// 字段说明：
//
//	ID        — 自增主键
//	TagName   — 标签名，唯一，最长 32 字符（如 "搞笑"、"音乐"、"游戏"）
//	Status    — 1:启用 0:禁用，仅启用状态的标签可在上传时选择
//	CreatedAt / UpdatedAt — GORM 自动管理的时间戳
//	DeletedAt — GORM 软删除标记
type Tags struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	TagName   string         `gorm:"unique;size:32;not null" json:"tagName"`
	Status    int            `gorm:"default:1" json:"status"` // 1:启用 0:禁用
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
