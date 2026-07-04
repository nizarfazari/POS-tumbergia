package services

import (
	"context"
	"fmt"

	"be-pos/internal/database"
	"be-pos/internal/models"
)

// MenuService handles menu business logic.
type MenuService struct{}

// NewMenuService creates a new MenuService.
func NewMenuService() *MenuService {
	return &MenuService{}
}

// CreateMenuRequest holds input for creating a menu item.
type CreateMenuRequest struct {
	Name       string `json:"name" binding:"required"`
	CategoryID uint   `json:"category_id" binding:"required"`
	Price      int    `json:"price" binding:"required,min=0"`
	Image      string `json:"image"`
	Status     string `json:"status"`
	IsFavorite bool   `json:"is_favorite"`
}

// UpdateMenuRequest holds input for updating a menu item.
type UpdateMenuRequest struct {
	Name       string `json:"name,omitempty"`
	CategoryID uint   `json:"category_id,omitempty"`
	Price      int    `json:"price,omitempty"`
	Image      *string `json:"image,omitempty"`
	Status     string `json:"status,omitempty"`
	IsFavorite *bool  `json:"is_favorite,omitempty"`
}

// GetAll returns all menu items.
func (s *MenuService) GetAll(ctx context.Context) ([]models.MenuItem, error) {
	var items []models.MenuItem
	if err := database.DB.WithContext(ctx).Preload("Category").Find(&items).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch menu items: %w", err)
	}
	return items, nil
}

// GetByID returns a single menu item.
func (s *MenuService) GetByID(ctx context.Context, id uint) (*models.MenuItem, error) {
	var item models.MenuItem
	if err := database.DB.WithContext(ctx).Preload("Category").First(&item, id).Error; err != nil {
		return nil, fmt.Errorf("menu item not found")
	}
	return &item, nil
}

// Create adds a new menu item.
func (s *MenuService) Create(ctx context.Context, req CreateMenuRequest) (*models.MenuItem, error) {
	item := models.MenuItem{
		Name:       req.Name,
		CategoryID: req.CategoryID,
		Price:      req.Price,
		Image:      req.Image,
		Status:     req.Status,
		IsFavorite: req.IsFavorite,
	}
	if item.Status == "" {
		item.Status = "Available"
	}

	if err := database.DB.WithContext(ctx).Create(&item).Error; err != nil {
		return nil, fmt.Errorf("failed to create menu item: %w", err)
	}
	return &item, nil
}

// Update modifies an existing menu item.
func (s *MenuService) Update(ctx context.Context, id uint, req UpdateMenuRequest) (*models.MenuItem, error) {
	item, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		item.Name = req.Name
	}
	if req.CategoryID > 0 {
		item.CategoryID = req.CategoryID
	}
	if req.Price > 0 {
		item.Price = req.Price
	}
	if req.Image != nil {
		item.Image = *req.Image
	}
	if req.Status != "" {
		item.Status = req.Status
	}
	if req.IsFavorite != nil {
		item.IsFavorite = *req.IsFavorite
	}

	if err := database.DB.WithContext(ctx).Save(item).Error; err != nil {
		return nil, fmt.Errorf("failed to update menu item: %w", err)
	}
	return item, nil
}

// Delete removes a menu item.
func (s *MenuService) Delete(ctx context.Context, id uint) error {
	// Check if the menu item has been used in any transactions
	var count int64
	if err := database.DB.WithContext(ctx).Model(&models.TransactionItem{}).Where("menu_item_id = ?", id).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check item usage: %w", err)
	}
	if count > 0 {
		return fmt.Errorf("tidak dapat menghapus item ini karena sudah tercatat di %d transaksi. Sebaiknya ubah status menjadi 'Out of Stock' saja", count)
	}

	if err := database.DB.WithContext(ctx).Delete(&models.MenuItem{}, id).Error; err != nil {
		return fmt.Errorf("gagal menghapus menu item: %w", err)
	}
	return nil
}
