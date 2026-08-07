package repository

import (
	"fmt"

	model "github.com/test-aa-utl/Spire/internal/models"
	"github.com/test-aa-utl/Spire/pkg/database"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository() *UserRepository {
	return &UserRepository{db: database.DB}
}

func (r *UserRepository) Create(user *model.User) error {
	if r.db == nil {
		return fmt.Errorf("数据库不可用")
	}
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	if r.db == nil {
		return nil, fmt.Errorf("数据库不可用")
	}
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Update(user *model.User) error {
	if r.db == nil {
		return fmt.Errorf("数据库不可用")
	}
	return r.db.Save(user).Error
}
