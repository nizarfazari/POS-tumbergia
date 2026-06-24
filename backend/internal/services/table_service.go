package services

import (
	"context"
	"fmt"

	"be-pos/internal/database"
	"be-pos/internal/models"
)

// TableService handles table business logic.
type TableService struct{}

// NewTableService creates a new TableService.
func NewTableService() *TableService {
	return &TableService{}
}

// CreateTableRequest holds input for creating a table.
type CreateTableRequest struct {
	TableID string `json:"table_id" binding:"required"`
	Seats   int    `json:"seats" binding:"required,min=1"`
	Status  string `json:"status"`
	OrderID string `json:"order_id,omitempty"`
}

// UpdateTableRequest holds input for updating a table.
type UpdateTableRequest struct {
	Seats   int     `json:"seats,omitempty"`
	Status  string  `json:"status,omitempty"`
	OrderID *string `json:"order_id,omitempty"`
}

// GetAll returns all tables.
func (s *TableService) GetAll(ctx context.Context) ([]models.Table, error) {
	var tables []models.Table
	if err := database.DB.WithContext(ctx).Find(&tables).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch tables: %w", err)
	}
	return tables, nil
}

// GetByID returns a table by ID.
func (s *TableService) GetByID(ctx context.Context, id uint) (*models.Table, error) {
	var table models.Table
	if err := database.DB.WithContext(ctx).First(&table, id).Error; err != nil {
		return nil, fmt.Errorf("table not found")
	}
	return &table, nil
}

// Create adds a new table.
func (s *TableService) Create(ctx context.Context, req CreateTableRequest) (*models.Table, error) {
	table := models.Table{
		TableID: req.TableID,
		Seats:   req.Seats,
		Status:  req.Status,
	}
	if table.Status == "" {
		table.Status = "Free"
	}
	if req.OrderID != "" {
		table.OrderID = &req.OrderID
	}

	if err := database.DB.WithContext(ctx).Create(&table).Error; err != nil {
		return nil, fmt.Errorf("failed to create table: %w", err)
	}
	return &table, nil
}

// Update modifies an existing table.
func (s *TableService) Update(ctx context.Context, id uint, req UpdateTableRequest) (*models.Table, error) {
	table, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Seats > 0 {
		table.Seats = req.Seats
	}
	if req.Status != "" {
		table.Status = req.Status
	}
	if req.OrderID != nil {
		if *req.OrderID == "" {
			table.OrderID = nil
		} else {
			table.OrderID = req.OrderID
		}
	}

	if err := database.DB.WithContext(ctx).Save(table).Error; err != nil {
		return nil, fmt.Errorf("failed to update table: %w", err)
	}
	return table, nil
}

// Delete removes a table.
func (s *TableService) Delete(ctx context.Context, id uint) error {
	if err := database.DB.WithContext(ctx).Delete(&models.Table{}, id).Error; err != nil {
		return fmt.Errorf("failed to delete table: %w", err)
	}
	return nil
}
