package handlers

import (
	"net/http"

	"be-pos/internal/services"
	"be-pos/internal/utils"

	"github.com/gin-gonic/gin"
)

// SettingHandler handles settings HTTP requests.
type SettingHandler struct {
	service *services.SettingService
}

// NewSettingHandler creates a new SettingHandler.
func NewSettingHandler() *SettingHandler {
	return &SettingHandler{service: services.NewSettingService()}
}

// GetAll returns all settings.
func (h *SettingHandler) GetAll(c *gin.Context) {
	settings, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, settings)
}

// GetByKey returns a single setting.
func (h *SettingHandler) GetByKey(c *gin.Context) {
	key := c.Param("key")
	setting, err := h.service.GetByKey(c.Request.Context(), key)
	if err != nil {
		utils.Error(c, http.StatusNotFound, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, setting)
}

// Upsert creates or updates a setting.
func (h *SettingHandler) Upsert(c *gin.Context) {
	var req struct {
		Key   string `json:"key" binding:"required"`
		Value string `json:"value" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	setting, err := h.service.Upsert(c.Request.Context(), req.Key, req.Value)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, setting)
}

// Delete removes a setting.
func (h *SettingHandler) Delete(c *gin.Context) {
	key := c.Param("key")
	if err := h.service.Delete(c.Request.Context(), key); err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, gin.H{"message": "deleted"})
}
