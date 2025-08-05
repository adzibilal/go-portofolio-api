package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"portfolio-api/internal/models"
	"portfolio-api/internal/repositories"
)

type BlogController struct {
	blogRepo *repositories.BlogRepository
}

func NewBlogController(blogRepo *repositories.BlogRepository) *BlogController {
	return &BlogController{
		blogRepo: blogRepo,
	}
}

func (bc *BlogController) GetAll(c *gin.Context) {
	blogs, err := bc.blogRepo.FindAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch blogs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Blogs retrieved successfully",
		"data":    blogs,
	})
}

func (bc *BlogController) GetPublished(c *gin.Context) {
	blogs, err := bc.blogRepo.FindPublished()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch published blogs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Published blogs retrieved successfully",
		"data":    blogs,
	})
}

func (bc *BlogController) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blog ID"})
		return
	}

	blog, err := bc.blogRepo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Blog not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Blog retrieved successfully",
		"data":    blog,
	})
}

func (bc *BlogController) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")

	blog, err := bc.blogRepo.FindBySlug(slug)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Blog not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Blog retrieved successfully",
		"data":    blog,
	})
}

func (bc *BlogController) Create(c *gin.Context) {
	var createReq models.CreateBlogRequest
	if err := c.ShouldBindJSON(&createReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	blog := &models.Blog{
		Title:   createReq.Title,
		Content: createReq.Content,
		Excerpt: createReq.Excerpt,
		ImageURL: createReq.ImageURL,
		Slug:    createReq.Slug,
		Status:  createReq.Status,
	}

	if blog.Status == "" {
		blog.Status = "draft"
	}

	if err := bc.blogRepo.Create(blog); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create blog"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Blog created successfully",
		"data":    blog,
	})
}

func (bc *BlogController) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blog ID"})
		return
	}

	var updateReq models.UpdateBlogRequest
	if err := c.ShouldBindJSON(&updateReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request data"})
		return
	}

	blog, err := bc.blogRepo.FindByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Blog not found"})
		return
	}

	// Update fields if provided
	if updateReq.Title != "" {
		blog.Title = updateReq.Title
	}
	if updateReq.Content != "" {
		blog.Content = updateReq.Content
	}
	if updateReq.Excerpt != "" {
		blog.Excerpt = updateReq.Excerpt
	}
	if updateReq.ImageURL != "" {
		blog.ImageURL = updateReq.ImageURL
	}
	if updateReq.Slug != "" {
		blog.Slug = updateReq.Slug
	}
	if updateReq.Status != "" {
		blog.Status = updateReq.Status
	}

	if err := bc.blogRepo.Update(blog); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update blog"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Blog updated successfully",
		"data":    blog,
	})
}

func (bc *BlogController) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid blog ID"})
		return
	}

	if err := bc.blogRepo.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete blog"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Blog deleted successfully",
	})
} 