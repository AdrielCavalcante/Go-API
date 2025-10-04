package repository

import (
	"go-api/model"
	"gorm.io/gorm"
)

type UserRepository interface {
	GetAll() ([]model.User, error)
	GetByID(id uint) (model.User, error)
	Create(user *model.User) error
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

func (r *userRepository) GetAll() ([]model.User, error) {
	var users []model.User
	err := r.db.Preload("Posts").Find(&users).Error
	return users, err
}

func (r *userRepository) GetByID(id uint) (model.User, error) {
	var user model.User
	err := r.db.Preload("Posts").First(&user, id).Error
	return user, err
}

func (r *userRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}
