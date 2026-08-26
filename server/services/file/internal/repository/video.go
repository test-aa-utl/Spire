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

func (r *VideoRepository) Create(video *models.Video) error {
	if r.db == nil {
		return fmt.Errorf("数据库不可用")
	}
	return r.db.Create(video).Error
}
