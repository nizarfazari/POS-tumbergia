package handlers

import (
	"net/http"
	"time"

	"be-pos/internal/services"
	"be-pos/internal/utils"

	"github.com/gin-gonic/gin"
)

// DailyReportHandler handles daily report HTTP requests.
type DailyReportHandler struct {
	service *services.DailyReportService
}

// NewDailyReportHandler creates a new DailyReportHandler.
func NewDailyReportHandler() *DailyReportHandler {
	return &DailyReportHandler{service: services.NewDailyReportService()}
}

// GetDailyReport returns the daily report for a given date (default: today).
func (h *DailyReportHandler) GetDailyReport(c *gin.Context) {
	date := c.Query("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	report, err := h.service.GetDailyReport(c.Request.Context(), date)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, report)
}
