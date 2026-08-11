package repository

import (
	"fmt"

	model "github.com/test-aa-utl/Spire/internal/models"
	"github.com/test-aa-utl/Spire/pkg/database"

	"gorm.io/gorm"
)

// 标签表
type TagsRepository struct {
	db *gorm.DB
}

func NewTagsRepository() *TagsRepository {
	return &TagsRepository{db: database.DB}
}

func (r *TagsRepository) FindByTagName(name string) (*model.Tags, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var tag model.Tags
	err := r.db.Where("tag_name = ?", name).First(&tag).Error
	if err != nil {
		return nil, err
	}
	return &tag, nil
}

func (r *TagsRepository) FindAllEnabled() ([]model.Tags, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var tags []model.Tags
	err := r.db.Where("status = ?", 1).Find(&tags).Error
	if err != nil {
		return nil, err
	}
	return tags, nil
}
