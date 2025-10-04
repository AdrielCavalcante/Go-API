package repository

import (
	"go-api/model"

	"gorm.io/gorm"
)

type PostRepository interface {
	GetAll() ([]model.Post, error)
	GetByID(id uint) (model.Post, error)
	GetByAuthorID(authorID uint) ([]model.Post, error)
	Create(post *model.Post) error
	Update(post *model.Post) error
	Delete(id uint) error
}

type postRepository struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepository {
	return &postRepository{db}
}

func (r *postRepository) GetAll() ([]model.Post, error) {
	var posts []model.Post
	err := r.db.Preload("Author").Find(&posts).Error
	return posts, err
}

func (r *postRepository) GetByID(id uint) (model.Post, error) {
	var post model.Post
	err := r.db.Preload("Author").First(&post, id).Error
	return post, err
}

func (r *postRepository) GetByAuthorID(authorID uint) ([]model.Post, error) {
	var posts []model.Post
	err := r.db.Preload("Author").Where("author_id = ?", authorID).Find(&posts).Error
	return posts, err
}

func (r *postRepository) Create(post *model.Post) error {
	err := r.db.Create(post).Error
	if err != nil {
		return err
	}

	// Carregar o autor após criar o post
	return r.db.Preload("Author").First(post, post.ID).Error
}

func (r *postRepository) Update(post *model.Post) error {
	err := r.db.Save(post).Error
	if err != nil {
		return err
	}

	// Carregar o autor após atualizar o post
	return r.db.Preload("Author").First(post, post.ID).Error
}

func (r *postRepository) Delete(id uint) error {
	return r.db.Delete(&model.Post{}, id).Error
}
