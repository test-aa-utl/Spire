package repository

import (
	"fmt"

	model "github.com/test-aa-utl/Spire/internal/models"
	"github.com/test-aa-utl/Spire/pkg/database"

	"gorm.io/gorm"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository() *VideoRepository {
	return &VideoRepository{db: database.DB}
}

func (r *VideoRepository) Create(video *model.Video) error {
	if r.db == nil {
		return fmt.Errorf("数据库不可用")
	}
	return r.db.Create(video).Error
}

func (r *VideoRepository) FindByID(id uint) (*model.Video, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var video model.Video
	err := r.db.First(&video, id).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) FindByUserID(userID uint, page, pageSize int) ([]model.Video, int64, error) {
	if r.db == nil {
		return nil, 0, fmt.Errorf("数据库不可用")
	}
	var videos []model.Video
	var total int64

	query := r.db.Model(&model.Video{}).Where("user_id = ?", userID)
	query.Count(&total)

	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&videos).Error
	if err != nil {
		return nil, 0, err
	}
	return videos, total, nil
}

func (r *VideoRepository) Delete(id uint) error {
	if r.db == nil {
		return fmt.Errorf("数据库不可用")
	}
	return r.db.Delete(&model.Video{}, id).Error
}

func (r *VideoRepository) FindHot(limit int) ([]model.Video, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var videos []model.Video
	err := r.db.Order("created_at DESC").Limit(limit).Find(&videos).Error
	if err != nil {
		return nil, err
	}
	return videos, nil
}
