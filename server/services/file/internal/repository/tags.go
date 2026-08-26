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

func (r *TagsRepository) FindByTagName(name string) (*models.Tags, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var tag models.Tags
	err := r.db.Where("tag_name = ?", name).First(&tag).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}
