package services

import (
	"context"
	"fmt"
	"time"

	"be-pos/internal/database"
	"be-pos/internal/models"
	"be-pos/internal/utils"
)

// TransactionService handles transaction business logic.
type TransactionService struct{}

// NewTransactionService creates a new TransactionService.
func NewTransactionService() *TransactionService {
	return &TransactionService{}
}

// CreateTransactionRequest holds input for creating a transaction.
type CreateTransactionRequest struct {
	Items         []TransactionItemRequest `json:"items" binding:"required,min=1"`
	PaymentMethod string                   `json:"payment_method" binding:"required,oneof=cash qris"`
	TableNumber   string                   `json:"table_number" binding:"required"`
	CustomerName  string                   `json:"customer_name"`
}

// UpdateStatusRequest holds input for updating order status.
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=waiting complete"`
}

// TransactionItemRequest holds a single item in a transaction.
type TransactionItemRequest struct {
	MenuItemID uint `json:"menu_item_id" binding:"required"`
	Quantity   int  `json:"quantity" binding:"required,min=1"`
}

// GetAll returns all transactions ordered by newest first, optionally filtered by status.
func (s *TransactionService) GetAll(ctx context.Context, status string) ([]models.Transaction, error) {
	var transactions []models.Transaction
	query := database.DB.WithContext(ctx).Preload("Items.MenuItem").Order("timestamp DESC")
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if err := query.Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch transactions: %w", err)
	}
	return transactions, nil
}

// GetByID returns a single transaction.
func (s *TransactionService) GetByID(ctx context.Context, id uint) (*models.Transaction, error) {
	var txn models.Transaction
	if err := database.DB.WithContext(ctx).Preload("Items.MenuItem").First(&txn, id).Error; err != nil {
		return nil, fmt.Errorf("transaction not found")
	}
	return &txn, nil
}

// GetToday returns today's transactions.
func (s *TransactionService) GetToday(ctx context.Context) ([]models.Transaction, error) {
	today := time.Now().Format("2006-01-02")
	var transactions []models.Transaction
	if err := database.DB.WithContext(ctx).Preload("Items.MenuItem").Where("date = ?", today).Order("timestamp DESC").Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch today's transactions: %w", err)
	}
	return transactions, nil
}

// Create creates a new transaction (order) with status "waiting".
func (s *TransactionService) Create(ctx context.Context, req CreateTransactionRequest) (*models.Transaction, error) {
	now := time.Now()
	date := now.Format("2006-01-02")

	// Auto-generate customer name if empty (Pelanggan-XX, resets daily)
	customerName := req.CustomerName
	if customerName == "" {
		name, err := s.generateCustomerName(ctx, date)
		if err != nil {
			return nil, fmt.Errorf("failed to generate customer name: %w", err)
		}
		customerName = name
	}

	txn := models.Transaction{
		TransactionID: utils.GenerateTransactionID(),
		PaymentMethod: req.PaymentMethod,
		Status:        "waiting",
		TableNumber:   req.TableNumber,
		CustomerName:  customerName,
		Timestamp:     now,
		Date:          date,
	}

	var total int
	var items []models.TransactionItem

	for _, itemReq := range req.Items {
		var menuItem models.MenuItem
		if err := database.DB.WithContext(ctx).First(&menuItem, itemReq.MenuItemID).Error; err != nil {
			return nil, fmt.Errorf("menu item %d not found", itemReq.MenuItemID)
		}

		if menuItem.Status != "Available" {
			return nil, fmt.Errorf("menu item %s is not available", menuItem.Name)
		}

		itemTotal := menuItem.Price * itemReq.Quantity
		total += itemTotal

		items = append(items, models.TransactionItem{
			MenuItemID: itemReq.MenuItemID,
			Name:       menuItem.Name,
			Price:      menuItem.Price,
			Quantity:   itemReq.Quantity,
		})
	}

	txn.Total = total

	if err := database.DB.WithContext(ctx).Create(&txn).Error; err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Set transaction ID for items
	for i := range items {
		items[i].TransactionID = txn.ID
	}

	if err := database.DB.WithContext(ctx).Create(&items).Error; err != nil {
		return nil, fmt.Errorf("failed to create transaction items: %w", err)
	}

	// Reload with items
	if err := database.DB.WithContext(ctx).Preload("Items.MenuItem").First(&txn, txn.ID).Error; err != nil {
		return nil, err
	}

	return &txn, nil
}

// generateCustomerName creates a default customer name like "Pelanggan-01".
// The counter resets daily.
func (s *TransactionService) generateCustomerName(ctx context.Context, date string) (string, error) {
	var maxName string
	err := database.DB.WithContext(ctx).
		Model(&models.Transaction{}).
		Where("date = ? AND customer_name LIKE ?", date, "Pelanggan-%").
		Order("customer_name DESC").
		Limit(1).
		Pluck("customer_name", &maxName).Error

	if err != nil || maxName == "" {
		return "Pelanggan-01", nil
	}

	// Parse the number from e.g. "Pelanggan-05"
	var num int
	if _, scanErr := fmt.Sscanf(maxName, "Pelanggan-%d", &num); scanErr != nil || num < 0 {
		return "Pelanggan-01", nil
	}

	return fmt.Sprintf("Pelanggan-%02d", num+1), nil
}

// UpdateStatus updates the status of an order.
func (s *TransactionService) UpdateStatus(ctx context.Context, id uint, req UpdateStatusRequest) (*models.Transaction, error) {
	var txn models.Transaction
	if err := database.DB.WithContext(ctx).First(&txn, id).Error; err != nil {
		return nil, fmt.Errorf("transaction not found")
	}

	txn.Status = req.Status
	if err := database.DB.WithContext(ctx).Save(&txn).Error; err != nil {
		return nil, fmt.Errorf("failed to update status: %w", err)
	}

	// Reload with items
	if err := database.DB.WithContext(ctx).Preload("Items.MenuItem").First(&txn, id).Error; err != nil {
		return nil, err
	}

	return &txn, nil
}
