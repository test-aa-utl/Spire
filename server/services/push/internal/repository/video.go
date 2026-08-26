package repository

import (
	"fmt"

	"github.com/test-aa-utl/Spire/common/models"
	"github.com/test-aa-utl/Spire/common/pkg/database"

	"gorm.io/gorm"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository() *VideoRepository {
	return &VideoRepository{db: database.DB}
}

func (r *VideoRepository) FindHot(limit int) ([]models.Video, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var videos []models.Video
	err := r.db.Order("created_at DESC").Limit(limit).Find(&videos).Error
	if err != nil {
		return nil, err
	}
	return videos, nil
}
