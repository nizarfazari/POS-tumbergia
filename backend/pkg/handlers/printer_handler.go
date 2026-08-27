package handlers

import (
	"net/http"

	"be-pos/pkg/services"
	"be-pos/pkg/utils"

	"github.com/gin-gonic/gin"
)

type PrinterHandler struct {
	service *services.PrinterService
}

func NewPrinterHandler() *PrinterHandler {
	return &PrinterHandler{service: services.NewPrinterService()}
}

type printReceiptRequest struct {
	TransactionID string                  `json:"transaction_id" binding:"required"`
	Date          string                  `json:"date" binding:"required"`
	Time          string                  `json:"time" binding:"required"`
	TableNumber   string                  `json:"table_number"`
	CustomerName  string                  `json:"customer_name"`
	Items         []services.ReceiptItem  `json:"items" binding:"required"`
	Total         int                     `json:"total" binding:"required"`
	PaymentMethod string                  `json:"payment_method"`
	CashAmount    int                     `json:"cash_amount"`
	Change        int                     `json:"change"`
}

func (h *PrinterHandler) PrintReceipt(c *gin.Context) {
	var req printReceiptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	settingSvc := services.NewSettingService()
	portSetting, err := settingSvc.GetByKey(c.Request.Context(), "printer_port")
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "printer port not configured. Please set it in Settings")
		return
	}

	receiptData := &services.ReceiptData{
		TransactionID: req.TransactionID,
		Date:          req.Date,
		Time:          req.Time,
		TableNumber:   req.TableNumber,
		CustomerName:  req.CustomerName,
		Items:         req.Items,
		Total:         req.Total,
		PaymentMethod: req.PaymentMethod,
		CashAmount:    req.CashAmount,
		Change:        req.Change,
	}

	if err := h.service.PrintReceipt(portSetting.Value, receiptData); err != nil {
		utils.Error(c, http.StatusInternalServerError, "Failed to print: "+err.Error())
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"message": "receipt printed successfully"})
}

func (h *PrinterHandler) ListPorts(c *gin.Context) {
	ports, err := h.service.ListPorts()
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, ports)
}

func (h *PrinterHandler) TestPrint(c *gin.Context) {
	var req struct {
		Port string `json:"port" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	testData := &services.ReceiptData{
		TransactionID: "TEST-001",
		Date:          "04/07/2026",
		Time:          "00:00",
		TableNumber:   "-",
		CustomerName:  "Test Print",
		Items: []services.ReceiptItem{
			{Name: "Test Item", Quantity: 1, Price: 0},
		},
		Total:         0,
		PaymentMethod: "cash",
	}

	if err := h.service.PrintReceipt(req.Port, testData); err != nil {
		utils.Error(c, http.StatusInternalServerError, "Test print failed: "+err.Error())
		return
	}

	utils.Success(c, http.StatusOK, gin.H{"message": "test print sent successfully"})
}
