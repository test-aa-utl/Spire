package repository

import (
	"fmt"

	"github.com/test-aa-utl/Spire/common/models"
	"github.com/test-aa-utl/Spire/common/pkg/database"

	"gorm.io/gorm"
)

type TagsRepository struct {
	db *gorm.DB
}

func NewTagsRepository() *TagsRepository {
	return &TagsRepository{db: database.DB}
}

func (r *TagsRepository) FindAllEnabled() ([]models.Tags, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var tags []models.Tags
	err := r.db.Where("status = ?", 1).Find(&tags).Error
	if err != nil {
		return nil, err
	}
	return tags, nil
}
