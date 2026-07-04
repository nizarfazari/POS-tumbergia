package services

import (
	"context"
	"encoding/json"
	"fmt"

	"be-pos/internal/database"
	"be-pos/internal/models"
)

// DailyReport holds all data for a daily accounting report.
type DailyReport struct {
	Date         string                     `json:"date"`
	Transactions []models.Transaction       `json:"transactions"`
	CashRecord   *models.CashRecord         `json:"cash_record,omitempty"`
	Expenses     []models.ExpenseItem       `json:"expenses"`
	Summary      DailyReportSummary         `json:"summary"`
}

// DailyReportSummary holds calculated totals.
type DailyReportSummary struct {
	TotalSales       int `json:"total_sales"`
	TotalCashSales   int `json:"total_cash_sales"`
	TotalQrisSales   int `json:"total_qris_sales"`
	TotalExpenses    int `json:"total_expenses"`
	NetIncome        int `json:"net_income"`
	TransactionCount int `json:"transaction_count"`
}

// DailyReportService handles daily report generation.
type DailyReportService struct{}

// NewDailyReportService creates a new DailyReportService.
func NewDailyReportService() *DailyReportService {
	return &DailyReportService{}
}

// GetDailyReport returns a complete daily report for the given date.
func (s *DailyReportService) GetDailyReport(ctx context.Context, date string) (*DailyReport, error) {
	// 1. Fetch all transactions for the date (with items)
	var transactions []models.Transaction
	if err := database.DB.WithContext(ctx).
		Preload("Items.MenuItem").
		Where("date = ?", date).
		Order("timestamp ASC").
		Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch transactions: %w", err)
	}

	// 2. Fetch cash record for the date
	var cashRecord *models.CashRecord
	var rec models.CashRecord
	if err := database.DB.WithContext(ctx).Where("date = ?", date).First(&rec).Error; err == nil {
		cashRecord = &rec
	}

	// 3. Initialize expenses (ensures [] instead of null in JSON)
	expenses := make([]models.ExpenseItem, 0)

	// 4. Calculate summary
	summary := DailyReportSummary{
		TransactionCount: len(transactions),
	}

	for _, txn := range transactions {
		summary.TotalSales += txn.Total
		if txn.PaymentMethod == "cash" {
			summary.TotalCashSales += txn.Total
		} else if txn.PaymentMethod == "qris" {
			summary.TotalQrisSales += txn.Total
		}
	}

	// Parse expenses from cash record JSON
	if cashRecord != nil && cashRecord.Expenses != "" {
		var items []models.ExpenseItem
		if err := parseJSON(cashRecord.Expenses, &items); err == nil && len(items) > 0 {
			expenses = items
			for _, e := range items {
				summary.TotalExpenses += e.Amount
			}
		}
	}

	summary.NetIncome = summary.TotalSales - summary.TotalExpenses

	return &DailyReport{
		Date:         date,
		Transactions: transactions,
		CashRecord:   cashRecord,
		Expenses:     expenses,
		Summary:      summary,
	}, nil
}

// parseJSON is a helper to unmarshal JSON into a target.
func parseJSON(data string, target interface{}) error {
	return json.Unmarshal([]byte(data), target)
}
