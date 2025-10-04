package model

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	Password string `json:"-" gorm:"not null"` // "-" oculta a senha nas responses JSON
	Posts    []Post `json:"posts,omitempty" gorm:"foreignKey:AuthorID"`
}

// UserCreateRequest é usado para receber dados de criação de usuário (com senha)
type UserCreateRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
}

// ToUser converte UserCreateRequest para User
func (ucr *UserCreateRequest) ToUser() *User {
	return &User{
		Name:     ucr.Name,
		Email:    ucr.Email,
		Password: ucr.Password,
	}
}

// UserResponse é usado para responses que precisam mostrar dados do usuário sem a senha
type UserResponse struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ToResponse converte User para UserResponse (sem senha)
func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
	}
}
