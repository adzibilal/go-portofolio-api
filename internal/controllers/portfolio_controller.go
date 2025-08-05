package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"portfolio-api/internal/models"
	"portfolio-api/internal/repositories"
)

type PortfolioController struct {
	portfolioRepo *repositories.PortfolioRepository
}

func NewPortfolioController(portfolioRepo *repositories.PortfolioRepository) *PortfolioController {
	return &PortfolioController{
		portfolioRepo: portfolioRepo,
	}
}

func (pc *PortfolioController) GetAll(c *gin.Context) {
	portfolios, err := pc.portfolioRepo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch portfolios"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolios retrieved successfully",
		"data":    portfolios,
	})
}

func (pc *PortfolioController) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid portfolio ID"})
		return
	}

	portfolio, err := pc.portfolioRepo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Portfolio not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio retrieved successfully",
		"data":    portfolio,
	})
}

func (pc *PortfolioController) Create(c *gin.Context) {
	var createReq models.CreatePortfolioRequest
	if err := c.ShouldBindJSON(&createReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	portfolio := &models.Portfolio{
		Title:        createReq.Title,
		Description:  createReq.Description,
		ImageURL:     createReq.ImageURL,
		ProjectURL:   createReq.ProjectURL,
		GithubURL:    createReq.GithubURL,
		Technologies: createReq.Technologies,
	}

	if err := pc.portfolioRepo.Create(portfolio); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create portfolio"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Portfolio created successfully",
		"data":    portfolio,
	})
}

func (pc *PortfolioController) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid portfolio ID"})
		return
	}

	var updateReq models.UpdatePortfolioRequest
	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	portfolio, err := pc.portfolioRepo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Portfolio not found"})
		return
	}

	// Update fields if provided
	if updateReq.Title != "" {
		portfolio.Title = updateReq.Title
	}
	if updateReq.Description != "" {
		portfolio.Description = updateReq.Description
	}
	if updateReq.ImageURL != "" {
		portfolio.ImageURL = updateReq.ImageURL
	}
	if updateReq.ProjectURL != "" {
		portfolio.ProjectURL = updateReq.ProjectURL
	}
	if updateReq.GithubURL != "" {
		portfolio.GithubURL = updateReq.GithubURL
	}
	if len(updateReq.Technologies) > 0 {
		portfolio.Technologies = updateReq.Technologies
	}

	if err := pc.portfolioRepo.Update(portfolio); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update portfolio"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio updated successfully",
		"data":    portfolio,
	})
}

func (pc *PortfolioController) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid portfolio ID"})
		return
	}

	if err := pc.portfolioRepo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete portfolio"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Portfolio deleted successfully",
	})
} 