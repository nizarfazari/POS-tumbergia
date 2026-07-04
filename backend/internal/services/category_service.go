package services

import (
	"context"
	"fmt"

	"be-pos/internal/database"
	"be-pos/internal/models"
)

// CategoryService handles category business logic.
type CategoryService struct{}

// NewCategoryService creates a new CategoryService.
func NewCategoryService() *CategoryService {
	return &CategoryService{}
}

// GetAll returns all categories.
func (s *CategoryService) GetAll(ctx context.Context) ([]models.Category, error) {
	var categories []models.Category
	if err := database.DB.WithContext(ctx).Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch categories: %w", err)
	}
	return categories, nil
}

// GetByID returns a category by ID.
func (s *CategoryService) GetByID(ctx context.Context, id uint) (*models.Category, error) {
	var category models.Category
	if err := database.DB.WithContext(ctx).First(&category, id).Error; err != nil {
		return nil, fmt.Errorf("category not found")
	}
	return &category, nil
}

// Create creates a new category.
func (s *CategoryService) Create(ctx context.Context, name string) (*models.Category, error) {
	category := models.Category{Name: name}
	if err := database.DB.WithContext(ctx).Create(&category).Error; err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}
	return &category, nil
}

// Update updates a category name.
func (s *CategoryService) Update(ctx context.Context, id uint, name string) (*models.Category, error) {
	var category models.Category
	if err := database.DB.WithContext(ctx).First(&category, id).Error; err != nil {
		return nil, fmt.Errorf("category not found")
	}
	category.Name = name
	if err := database.DB.WithContext(ctx).Save(&category).Error; err != nil {
		return nil, fmt.Errorf("failed to update category: %w", err)
	}
	return &category, nil
}

// Delete removes a category.
func (s *CategoryService) Delete(ctx context.Context, id uint) error {
	if err := database.DB.WithContext(ctx).Delete(&models.Category{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete category: %w", err)
	}
	return nil
}
