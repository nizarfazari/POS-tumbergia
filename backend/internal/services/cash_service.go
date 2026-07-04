package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"be-pos/internal/database"
	"be-pos/internal/models"
)

// CashService handles daily cash management business logic.
type CashService struct{}

// NewCashService creates a new CashService.
func NewCashService() *CashService {
	return &CashService{}
}

// SetOpeningCashRequest holds input for setting opening cash.
type SetOpeningCashRequest struct {
	Amount int `json:"amount" binding:"required,min=0"`
}

// SetActualCashRequest holds input for setting actual cash.
type SetActualCashRequest struct {
	Amount int `json:"amount" binding:"required,min=0"`
}

// CloseDayRequest holds input for closing the day.
type CloseDayRequest struct {
	ClosingCash int `json:"closing_cash" binding:"required,min=0"`
}

// AddExpenseRequest holds input for adding an expense.
type AddExpenseRequest struct {
	Description string `json:"description" binding:"required"`
	Amount      int    `json:"amount" binding:"required,min=1"`
}

// GetToday returns today's cash record.
func (s *CashService) GetToday(ctx context.Context) (*models.CashRecord, error) {
	today := time.Now().Format("2006-01-02")
	var record models.CashRecord
	if err := database.DB.WithContext(ctx).Where("date = ?", today).First(&record).Error; err != nil {
		return nil, fmt.Errorf("no cash record for today")
	}
	return &record, nil
}

// SetOpeningCash sets or updates today's opening cash.
func (s *CashService) SetOpeningCash(ctx context.Context, req SetOpeningCashRequest) (*models.CashRecord, error) {
	today := time.Now().Format("2006-01-02")
	var record models.CashRecord

	err := database.DB.WithContext(ctx).Where("date = ?", today).First(&record).Error
	if err != nil {
		// Create new record
		record = models.CashRecord{
			Date:        today,
			OpeningCash: req.Amount,
		}
		if err := database.DB.WithContext(ctx).Create(&record).Error; err != nil {
			return nil, fmt.Errorf("failed to create cash record: %w", err)
		}
		return &record, nil
	}

	record.OpeningCash = req.Amount
	if err := database.DB.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, fmt.Errorf("failed to update cash record: %w", err)
	}
	return &record, nil
}

// SetActualCash sets today's actual cash counted.
func (s *CashService) SetActualCash(ctx context.Context, req SetActualCashRequest) (*models.CashRecord, error) {
	today := time.Now().Format("2006-01-02")
	var record models.CashRecord

	err := database.DB.WithContext(ctx).Where("date = ?", today).First(&record).Error
	if err != nil {
		record = models.CashRecord{
			Date:       today,
			ActualCash: &req.Amount,
		}
		if err := database.DB.WithContext(ctx).Create(&record).Error; err != nil {
			return nil, fmt.Errorf("failed to create cash record: %w", err)
		}
		return &record, nil
	}

	record.ActualCash = &req.Amount
	if err := database.DB.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, fmt.Errorf("failed to update cash record: %w", err)
	}
	return &record, nil
}

// CloseDay sets today's closing cash.
func (s *CashService) CloseDay(ctx context.Context, req CloseDayRequest) (*models.CashRecord, error) {
	today := time.Now().Format("2006-01-02")
	var record models.CashRecord

	err := database.DB.WithContext(ctx).Where("date = ?", today).First(&record).Error
	if err != nil {
		record = models.CashRecord{
			Date:        today,
			ClosingCash: &req.ClosingCash,
		}
		if err := database.DB.WithContext(ctx).Create(&record).Error; err != nil {
			return nil, fmt.Errorf("failed to create cash record: %w", err)
		}
		return &record, nil
	}

	record.ClosingCash = &req.ClosingCash
	if err := database.DB.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, fmt.Errorf("failed to update cash record: %w", err)
	}
	return &record, nil
}

// AddExpense adds an expense entry to today's cash record.
func (s *CashService) AddExpense(ctx context.Context, req AddExpenseRequest) (*models.CashRecord, error) {
	today := time.Now().Format("2006-01-02")
	var record models.CashRecord

	err := database.DB.WithContext(ctx).Where("date = ?", today).First(&record).Error
	if err != nil {
		// Create a new cash record with 0 opening cash if none exists
		expenses := []models.ExpenseItem{{
			Description: req.Description,
			Amount:      req.Amount,
		}}
		bytes, _ := json.Marshal(expenses)
		record = models.CashRecord{
			Date:        today,
			OpeningCash: 0,
			Expenses:    string(bytes),
		}
		if err := database.DB.WithContext(ctx).Create(&record).Error; err != nil {
			return nil, fmt.Errorf("failed to create cash record: %w", err)
		}
		return &record, nil
	}

	// Parse existing expenses
	var expenses []models.ExpenseItem
	if record.Expenses != "" {
		json.Unmarshal([]byte(record.Expenses), &expenses)
	}

	// Append new expense
	expenses = append(expenses, models.ExpenseItem{
		Description: req.Description,
		Amount:      req.Amount,
	})

	// Marshal back
	bytes, _ := json.Marshal(expenses)
	record.Expenses = string(bytes)

	if err := database.DB.WithContext(ctx).Save(&record).Error; err != nil {
		return nil, fmt.Errorf("failed to update cash record: %w", err)
	}
	return &record, nil
}
