package handlers

import (
	"net/http"
	"strconv"

	"be-pos/internal/services"
	"be-pos/internal/utils"

	"github.com/gin-gonic/gin"
)

// TransactionHandler handles transaction HTTP requests.
type TransactionHandler struct {
	service *services.TransactionService
}

// NewTransactionHandler creates a new TransactionHandler.
func NewTransactionHandler() *TransactionHandler {
	return &TransactionHandler{service: services.NewTransactionService()}
}

// GetAll returns all transactions, optionally filtered by status.
func (h *TransactionHandler) GetAll(c *gin.Context) {
	status := c.Query("status")
	transactions, err := h.service.GetAll(c.Request.Context(), status)
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, transactions)
}

// GetToday returns today's transactions.
func (h *TransactionHandler) GetToday(c *gin.Context) {
	transactions, err := h.service.GetToday(c.Request.Context())
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, transactions)
}

// GetByID returns a single transaction.
func (h *TransactionHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	txn, err := h.service.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		utils.Error(c, http.StatusNotFound, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, txn)
}

// Create creates a new transaction (order).
func (h *TransactionHandler) Create(c *gin.Context) {
	var req services.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	txn, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusCreated, txn)
}

// UpdateStatus updates an order's status (e.g., waiting → complete).
func (h *TransactionHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	var req services.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	txn, err := h.service.UpdateStatus(c.Request.Context(), uint(id), req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, txn)
}
