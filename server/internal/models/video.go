package models

import (
	"time"

	"gorm.io/gorm"
)

// Video 视频表，存储已上传视频的元信息。
//
// 字段说明：
//
//	ID          — 自增主键
//	UserID      — 上传者 ID，关联 users 表
//	TagID       — 标签 ID，关联 tags 表（代码层手动关联，非数据库外键）
//	Tag         — 非持久化字段（gorm:"-"），仅用于运行时携带标签信息
//	Title       — 视频标题，最长 200 字符
//	Description — 视频简介，最长 1000 字符
//	FileName    — 用户上传时的原始文件名
//	FilePath    — 服务端存储的相对路径（如 videos/2026/08/11/uuid.mp4）
//	FileSize    — 文件大小（字节）
//	MimeType    — MIME 类型（如 video/mp4）
//	Duration    — 视频时长（秒），默认 0（预留，后续可接入 ffprobe 填充）
//	Width       — 视频宽度（像素），默认 0（预留）
//	Height      — 视频高度（像素），默认 0（预留）
//	Status      — 0:处理中 1:就绪 2:失败
//	CreatedAt / UpdatedAt — GORM 自动管理的时间戳
//	DeletedAt   — GORM 软删除标记，json:"-" 序列化时隐藏
type Video struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"index;not null" json:"user_id"`
	TagID       uint           `gorm:"index;not null;default:0" json:"tag_id"`
	Tag         Tags           `gorm:"-" json:"-"`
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
