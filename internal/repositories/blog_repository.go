package repositories

import (
	"gorm.io/gorm"
	"portfolio-api/internal/models"
	"portfolio-api/pkg/database"
)

type BlogRepository struct {
	db *gorm.DB
}

func NewBlogRepository() *BlogRepository {
	return &BlogRepository{
		db: database.GetDB(),
	}
}

func (r *BlogRepository) Create(blog *models.Blog) error {
	return r.db.Create(blog).Error
}

func (r *BlogRepository) FindByID(id uint) (*models.Blog, error) {
	var blog models.Blog
	err := r.db.First(&blog, id).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *BlogRepository) FindBySlug(slug string) (*models.Blog, error) {
	var blog models.Blog
	err := r.db.Where("slug = ?", slug).First(&blog).Error
	if err != nil {
		return nil, err
	}
	return &blog, nil
}

func (r *BlogRepository) FindAll() ([]models.Blog, error) {
	var blogs []models.Blog
	err := r.db.Find(&blogs).Error
	return blogs, err
}

func (r *BlogRepository) FindPublished() ([]models.Blog, error) {
	var blogs []models.Blog
	err := r.db.Where("status = ?", "published").Find(&blogs).Error
	return blogs, err
}

func (r *BlogRepository) Update(blog *models.Blog) error {
	return r.db.Save(blog).Error
}

func (r *BlogRepository) Delete(id uint) error {
	return r.db.Delete(&models.Blog{}, id).Error
} 