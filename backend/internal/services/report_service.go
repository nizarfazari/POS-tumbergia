package services

import (
	"context"
	"fmt"
	"time"

	"be-pos/internal/database"
	"be-pos/internal/models"
)

// ReportService handles report and analytics business logic.
type ReportService struct{}

// NewReportService creates a new ReportService.
func NewReportService() *ReportService {
	return &ReportService{}
}

// DashboardStats holds today's key metrics.
type DashboardStats struct {
	TodayRevenue    int `json:"today_revenue"`
	CashCount       int `json:"cash_count"`
	CashRevenue     int `json:"cash_revenue"`
	QrisCount       int `json:"qris_count"`
	QrisRevenue     int `json:"qris_revenue"`
	TotalOrders     int `json:"total_orders"`
}

// SalesByItem holds aggregated sales data for a single item.
type SalesByItem struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
	Revenue  int    `json:"revenue"`
}

// BestSellerItem extends SalesByItem with percentage and category info.
type BestSellerItem struct {
	ID           uint    `json:"id"`
	Name         string  `json:"name"`
	CategoryID   uint    `json:"category_id"`
	CategoryName string  `json:"category_name"`
	Quantity     int     `json:"quantity"`
	Revenue      int     `json:"revenue"`
	Percentage   float64 `json:"percentage"`
}

// PaymentBreakdown holds revenue per payment method.
type PaymentBreakdown struct {
	Cash struct {
		Revenue      int `json:"revenue"`
		Transactions int `json:"transactions"`
	} `json:"cash"`
	Qris struct {
		Revenue      int `json:"revenue"`
		Transactions int `json:"transactions"`
	} `json:"qris"`
}

// GetDashboardStats returns today's summary statistics.
func (s *ReportService) GetDashboardStats(ctx context.Context) (*DashboardStats, error) {
	today := time.Now().Format("2006-01-02")
	var transactions []models.Transaction
	if err := database.DB.WithContext(ctx).Where("date = ?", today).Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch stats: %w", err)
	}

	stats := &DashboardStats{}
	for _, t := range transactions {
		stats.TodayRevenue += t.Total
		stats.TotalOrders++
		if t.PaymentMethod == "cash" {
			stats.CashCount++
			stats.CashRevenue += t.Total
		} else {
			stats.QrisCount++
			stats.QrisRevenue += t.Total
		}
	}
	return stats, nil
}

// GetTodaySalesByItem returns today's aggregated sales by item.
func (s *ReportService) GetTodaySalesByItem(ctx context.Context) ([]SalesByItem, error) {
	today := time.Now().Format("2006-01-02")
	return s.getSalesByItemForDateRange(ctx, today, today)
}

// GetBestSellers returns best sellers for a given date range, optionally filtered by category.
func (s *ReportService) GetBestSellers(ctx context.Context, startDate, endDate string, categoryID uint) ([]BestSellerItem, error) {
	sales, err := s.getSalesByItemForDateRange(ctx, startDate, endDate)
	if err != nil {
		return nil, err
	}

	// Fetch category info for all sold items
	var itemIDs []uint
	for _, sale := range sales {
		itemIDs = append(itemIDs, sale.ID)
	}
	categoryMap := make(map[uint]struct {
		CategoryID   uint
		CategoryName string
	})
	if len(itemIDs) > 0 {
		var menuItems []models.MenuItem
		if err := database.DB.WithContext(ctx).Preload("Category").Where("id IN ?", itemIDs).Find(&menuItems).Error; err != nil {
			return nil, fmt.Errorf("failed to fetch menu items: %w", err)
		}
		for _, mi := range menuItems {
			categoryMap[mi.ID] = struct {
				CategoryID   uint
				CategoryName string
			}{
				CategoryID:   mi.CategoryID,
				CategoryName: mi.Category.Name,
			}
		}
	}

	totalQty := 0
	for _, s := range sales {
		totalQty += s.Quantity
	}

	var bestSellers []BestSellerItem
	for _, s := range sales {
		// Skip if category filter is active and doesn't match
		catInfo := categoryMap[s.ID]
		if categoryID > 0 && catInfo.CategoryID != categoryID {
			continue
		}

		percentage := 0.0
		if totalQty > 0 {
			percentage = float64(int(float64(s.Quantity)/float64(totalQty)*1000)) / 10
		}
		bestSellers = append(bestSellers, BestSellerItem{
			ID:           s.ID,
			Name:         s.Name,
			CategoryID:   catInfo.CategoryID,
			CategoryName: catInfo.CategoryName,
			Quantity:     s.Quantity,
			Revenue:      s.Revenue,
			Percentage:   percentage,
		})
	}
	return bestSellers, nil
}

// GetPaymentBreakdown returns payment method breakdown for a date range.
func (s *ReportService) GetPaymentBreakdown(ctx context.Context, startDate, endDate string) (*PaymentBreakdown, error) {
	var transactions []models.Transaction
	if err := database.DB.WithContext(ctx).Where("date BETWEEN ? AND ?", startDate, endDate).Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch transactions: %w", err)
	}

	breakdown := &PaymentBreakdown{}
	for _, t := range transactions {
		if t.PaymentMethod == "cash" {
			breakdown.Cash.Revenue += t.Total
			breakdown.Cash.Transactions++
		} else {
			breakdown.Qris.Revenue += t.Total
			breakdown.Qris.Transactions++
		}
	}
	return breakdown, nil
}

// GetRevenueForDateRange returns total revenue for a date range.
func (s *ReportService) GetRevenueForDateRange(ctx context.Context, startDate, endDate string) (int, error) {
	var total int
	if err := database.DB.WithContext(ctx).Model(&models.Transaction{}).Where("date BETWEEN ? AND ?", startDate, endDate).Select("COALESCE(SUM(total), 0)").Scan(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to calculate revenue: %w", err)
	}
	return total, nil
}

// getSalesByItemForDateRange aggregates sales by item for a date range.
func (s *ReportService) getSalesByItemForDateRange(ctx context.Context, startDate, endDate string) ([]SalesByItem, error) {
	var transactions []models.Transaction
	if err := database.DB.WithContext(ctx).Preload("Items").Where("date BETWEEN ? AND ?", startDate, endDate).Find(&transactions).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch transactions: %w", err)
	}

	itemMap := make(map[uint]*SalesByItem)
	for _, txn := range transactions {
		for _, item := range txn.Items {
			if _, ok := itemMap[item.MenuItemID]; !ok {
				itemMap[item.MenuItemID] = &SalesByItem{
					ID:   item.MenuItemID,
					Name: item.Name,
				}
			}
			itemMap[item.MenuItemID].Quantity += item.Quantity
			itemMap[item.MenuItemID].Revenue += item.Price * item.Quantity
		}
	}

	var result []SalesByItem
	for _, item := range itemMap {
		result = append(result, *item)
	}

	// Sort by quantity descending
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].Quantity > result[i].Quantity {
				result[i], result[j] = result[j], result[i]
			}
		}
	}
	return result, nil
}
