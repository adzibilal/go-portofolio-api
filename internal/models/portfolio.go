package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm"
)

type Portfolio struct {
	ID           uint           `json:"id" gorm:"primaryKey"`
	Title        string         `json:"title" gorm:"not null"`
	Description  string         `json:"description"`
	ImageURL     string         `json:"image_url"`
	ProjectURL   string         `json:"project_url"`
	GithubURL    string         `json:"github_url"`
	Technologies Technologies   `json:"technologies" gorm:"type:json"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type Technologies []string

// Value implements the driver.Valuer interface
func (t Technologies) Value() (driver.Value, error) {
	return json.Marshal(t)
}

// Scan implements the sql.Scanner interface
func (t *Technologies) Scan(value interface{}) error {
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, &t)
}

type CreatePortfolioRequest struct {
	Title        string       `json:"title" binding:"required"`
	Description  string       `json:"description"`
	ImageURL     string       `json:"image_url"`
	ProjectURL   string       `json:"project_url"`
	GithubURL    string       `json:"github_url"`
	Technologies Technologies `json:"technologies"`
}

type UpdatePortfolioRequest struct {
	Title        string       `json:"title"`
	Description  string       `json:"description"`
	ImageURL     string       `json:"image_url"`
	ProjectURL   string       `json:"project_url"`
	GithubURL    string       `json:"github_url"`
	Technologies Technologies `json:"technologies"`
} 