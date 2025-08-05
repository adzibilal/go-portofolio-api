package repositories

import (
	"gorm.io/gorm"
	"portfolio-api/internal/models"
	"portfolio-api/pkg/database"
)

type PortfolioRepository struct {
	db *gorm.DB
}

func NewPortfolioRepository() *PortfolioRepository {
	return &PortfolioRepository{
		db: database.GetDB(),
	}
}

func (r *PortfolioRepository) Create(portfolio *models.Portfolio) error {
	return r.db.Create(portfolio).Error
}

func (r *PortfolioRepository) FindByID(id uint) (*models.Portfolio, error) {
	var portfolio models.Portfolio
	err := r.db.First(&portfolio, id).Error
	if err != nil {
		return nil, err
	}
	return &portfolio, nil
}

func (r *PortfolioRepository) FindAll() ([]models.Portfolio, error) {
	var portfolios []models.Portfolio
	err := r.db.Find(&portfolios).Error
	return portfolios, err
}

func (r *PortfolioRepository) Update(portfolio *models.Portfolio) error {
	return r.db.Save(portfolio).Error
}

func (r *PortfolioRepository) Delete(id uint) error {
	return r.db.Delete(&models.Portfolio{}, id).Error
} 