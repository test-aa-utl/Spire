package models

import (
	"time"

	"gorm.io/gorm"
)

// User 用户表，存储注册用户的基本信息。
//
// 字段说明：
//
//	ID        — 自增主键
//	Username  — 登录名，唯一，最长 50 字符
//	Email     — 邮箱，唯一，最长 100 字符
//	Password  — bcrypt 哈希后的密码，json:"-" 序列化时隐藏
//	Role      — 角色，默认 "user"（预留 "admin"）
//	Status    — 1:启用 0:禁用
//	CreatedAt / UpdatedAt — GORM 自动管理的时间戳
//	DeletedAt — GORM 软删除标记
type User struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Username  string         `gorm:"unique;size:50;not null" json:"username"`
	Email     string         `gorm:"unique;size:100;not null" json:"email"`
	Password  string         `gorm:"size:255;not null" json:"-"`
	Role      string         `gorm:"size:20;default:'user'" json:"role"`
	Status    int            `gorm:"default:1" json:"status"` // 1:启用 0:禁用
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// TokenInfo 存储在 Redis 中的登录态信息，不映射数据库表。
//
// 用于 AuthMiddleware 校验后将用户信息注入 Gin Context。
type TokenInfo struct {
	UserID      uint   `json:"user_id"`
	Username    string `json:"username"`
	Role        string `json:"role"`
	AccessToken string `json:"access_token"`
}
