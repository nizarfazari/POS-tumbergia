package handlers

import (
	"net/http"

	"be-pos/internal/services"
	"be-pos/internal/utils"

	"github.com/gin-gonic/gin"
)

// CashHandler handles cash management HTTP requests.
type CashHandler struct {
	service *services.CashService
}

// NewCashHandler creates a new CashHandler.
func NewCashHandler() *CashHandler {
	return &CashHandler{service: services.NewCashService()}
}

// GetToday returns today's cash record.
func (h *CashHandler) GetToday(c *gin.Context) {
	record, err := h.service.GetToday(c.Request.Context())
	if err != nil {
		utils.Error(c, http.StatusNotFound, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, record)
}

// SetOpeningCash sets today's opening cash.
func (h *CashHandler) SetOpeningCash(c *gin.Context) {
	var req services.SetOpeningCashRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	record, err := h.service.SetOpeningCash(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, record)
}

// SetActualCash sets today's actual cash.
func (h *CashHandler) SetActualCash(c *gin.Context) {
	var req services.SetActualCashRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	record, err := h.service.SetActualCash(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, record)
}

// CloseDay closes the day with closing cash.
func (h *CashHandler) CloseDay(c *gin.Context) {
	var req services.CloseDayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	record, err := h.service.CloseDay(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, record)
}

// AddExpense adds an expense entry to today's cash record.
func (h *CashHandler) AddExpense(c *gin.Context) {
	var req services.AddExpenseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	record, err := h.service.AddExpense(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, record)
}
