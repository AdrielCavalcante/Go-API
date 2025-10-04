package model

import (
	"time"

	"gorm.io/gorm"
)

type Post struct {
	gorm.Model
	Title    string `json:"title"`
	Content  string `json:"content"`
	AuthorID uint   `json:"author_id"`
	Author   User   `json:"author" gorm:"foreignKey:AuthorID"`
}

// PostResponse é usado para responses que mostram dados do post com autor
type PostResponse struct {
	ID        uint         `json:"id"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
	Title     string       `json:"title"`
	Content   string       `json:"content"`
	AuthorID  uint         `json:"author_id"`
	Author    UserResponse `json:"author"`
}

// ToResponse converte Post para PostResponse (com autor seguro)
func (p *Post) ToResponse() PostResponse {
	return PostResponse{
		ID:        p.ID,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		Title:     p.Title,
		Content:   p.Content,
		AuthorID:  p.AuthorID,
		Author:    p.Author.ToResponse(),
	}
}
