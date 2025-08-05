package models

import (
	"time"

	"gorm.io/gorm"
)

type Blog struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Title     string         `json:"title" gorm:"not null"`
	Content   string         `json:"content" gorm:"type:text;not null"`
	Excerpt   string         `json:"excerpt"`
	ImageURL  string         `json:"image_url"`
	Slug      string         `json:"slug" gorm:"unique;not null"`
	Status    string         `json:"status" gorm:"default:'draft';check:status IN ('draft','published')"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type CreateBlogRequest struct {
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
	Excerpt  string `json:"excerpt"`
	ImageURL string `json:"image_url"`
	Slug     string `json:"slug" binding:"required"`
	Status   string `json:"status"`
}

type UpdateBlogRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	Excerpt  string `json:"excerpt"`
	ImageURL string `json:"image_url"`
	Slug     string `json:"slug"`
	Status   string `json:"status"`
}
