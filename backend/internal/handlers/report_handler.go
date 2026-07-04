package handlers

import (
	"fmt"
	"net/http"
	"time"

	"be-pos/internal/services"
	"be-pos/internal/utils"

	"github.com/gin-gonic/gin"
)

// ReportHandler handles report HTTP requests.
type ReportHandler struct {
	service *services.ReportService
}

// NewReportHandler creates a new ReportHandler.
func NewReportHandler() *ReportHandler {
	return &ReportHandler{service: services.NewReportService()}
}

// DashboardStats returns today's dashboard statistics.
func (h *ReportHandler) DashboardStats(c *gin.Context) {
	stats, err := h.service.GetDashboardStats(c.Request.Context())
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, stats)
}

// TodaySales returns today's sales by item.
func (h *ReportHandler) TodaySales(c *gin.Context) {
	sales, err := h.service.GetTodaySalesByItem(c.Request.Context())
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, sales)
}

// BestSellers returns best sellers for a period.
func (h *ReportHandler) BestSellers(c *gin.Context) {
	period := c.Query("period")
	if period == "" {
		period = "today"
	}

	now := time.Now()
	var startDate, endDate string

	switch period {
	case "today":
		startDate = now.Format("2006-01-02")
		endDate = startDate
	case "week":
		// Get start of week (Monday)
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := now.AddDate(0, 0, -weekday+1)
		startDate = start.Format("2006-01-02")
		endDate = now.Format("2006-01-02")
	case "month":
		startDate = now.Format("2006-01-01")
		endDate = now.Format("2006-01-02")
	default:
		startDate = c.Query("start_date")
		endDate = c.Query("end_date")
		if startDate == "" || endDate == "" {
			utils.Error(c, http.StatusBadRequest, "start_date and end_date are required for custom period")
			return
		}
	}

	// Parse optional category_id filter
	var categoryID uint = 0
	if catStr := c.Query("category_id"); catStr != "" {
		fmt.Sscanf(catStr, "%d", &categoryID)
	}

	bestSellers, err := h.service.GetBestSellers(c.Request.Context(), startDate, endDate, categoryID)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, bestSellers)
}

// PaymentBreakdown returns payment method breakdown.
func (h *ReportHandler) PaymentBreakdown(c *gin.Context) {
	period := c.Query("period")
	if period == "" {
		period = "today"
	}

	now := time.Now()
	var startDate, endDate string

	switch period {
	case "today":
		startDate = now.Format("2006-01-02")
		endDate = startDate
	case "week":
		weekday := int(now.Weekday())
		if weekday == 0 {
			weekday = 7
		}
		start := now.AddDate(0, 0, -weekday+1)
		startDate = start.Format("2006-01-02")
		endDate = now.Format("2006-01-02")
	case "month":
		startDate = now.Format("2006-01-01")
		endDate = now.Format("2006-01-02")
	default:
		startDate = c.Query("start_date")
		endDate = c.Query("end_date")
		if startDate == "" || endDate == "" {
			utils.Error(c, http.StatusBadRequest, "start_date and end_date are required")
			return
		}
	}

	breakdown, err := h.service.GetPaymentBreakdown(c.Request.Context(), startDate, endDate)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, breakdown)
}
