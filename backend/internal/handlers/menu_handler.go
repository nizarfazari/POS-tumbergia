package handlers

import (
	"net/http"
	"strconv"

	"be-pos/config"
	"be-pos/internal/services"
	"be-pos/internal/utils"

	"github.com/gin-gonic/gin"
)

// MenuHandler handles menu HTTP requests.
type MenuHandler struct {
	service *services.MenuService
	cfg     *config.Config
}

// NewMenuHandler creates a new MenuHandler.
func NewMenuHandler(cfg *config.Config) *MenuHandler {
	return &MenuHandler{service: services.NewMenuService(), cfg: cfg}
}

// GetAll returns all menu items.
func (h *MenuHandler) GetAll(c *gin.Context) {
	items, err := h.service.GetAll(c.Request.Context())
	if err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, items)
}

// GetByID returns a single menu item.
func (h *MenuHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	item, err := h.service.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		utils.Error(c, http.StatusNotFound, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, item)
}

// Create creates a new menu item.
func (h *MenuHandler) Create(c *gin.Context) {
	var req services.CreateMenuRequest
	req.Name = c.PostForm("name")
	req.CategoryID = parseUint(c.PostForm("category_id"))
	req.Price = parseInt(c.PostForm("price"))
	req.Status = c.PostForm("status")
	req.IsFavorite = c.PostForm("is_favorite") == "true"

	if req.Name == "" {
		utils.Error(c, http.StatusBadRequest, "name is required")
		return
	}
	if req.CategoryID == 0 {
		utils.Error(c, http.StatusBadRequest, "category_id is required")
		return
	}

	file, err := c.FormFile("image")
	if err == nil {
		imagePath, err := utils.UploadImage(file, h.cfg.UploadPath)
		if err != nil {
			utils.Error(c, http.StatusBadRequest, err.Error())
			return
		}
		req.Image = imagePath
	}

	item, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	utils.Success(c, http.StatusCreated, item)
}

// Update updates a menu item.
func (h *MenuHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	// Fetch existing item to clean up old image if needed
	existing, err := h.service.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		utils.Error(c, http.StatusNotFound, "menu item not found")
		return
	}

	var req services.UpdateMenuRequest
	if name := c.PostForm("name"); name != "" {
		req.Name = name
	}
	if catID := c.PostForm("category_id"); catID != "" {
		req.CategoryID = parseUint(catID)
	}
	if price := c.PostForm("price"); price != "" {
		req.Price = parseInt(price)
	}
	if status := c.PostForm("status"); status != "" {
		req.Status = status
	}
	if fav := c.PostForm("is_favorite"); fav != "" {
		favBool := fav == "true"
		req.IsFavorite = &favBool
	}

	// Handle image remove request (explicit clear)
	if c.PostForm("remove_image") == "true" {
		if existing.Image != "" {
			if delErr := utils.DeleteImage(existing.Image, h.cfg.UploadPath); delErr != nil {
				utils.Error(c, http.StatusInternalServerError, delErr.Error())
				return
			}
		}
		empty := ""
		req.Image = &empty
	} else {
		file, err := c.FormFile("image")
		if err == nil {
			// Delete old image before uploading new one
			if existing.Image != "" {
				_ = utils.DeleteImage(existing.Image, h.cfg.UploadPath)
			}
			imagePath, err := utils.UploadImage(file, h.cfg.UploadPath)
			if err != nil {
				utils.Error(c, http.StatusBadRequest, err.Error())
				return
			}
			req.Image = &imagePath
		}
	}

	item, err := h.service.Update(c.Request.Context(), uint(id), req)
	if err != nil {
		utils.Error(c, http.StatusNotFound, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, item)
}

// Delete removes a menu item.
func (h *MenuHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	// Fetch item to clean up its image
	existing, err := h.service.GetByID(c.Request.Context(), uint(id))
	if err == nil && existing.Image != "" {
		_ = utils.DeleteImage(existing.Image, h.cfg.UploadPath)
	}

	if err := h.service.Delete(c.Request.Context(), uint(id)); err != nil {
		utils.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.Success(c, http.StatusOK, gin.H{"message": "deleted"})
}

func parseUint(s string) uint {
	v, _ := strconv.ParseUint(s, 10, 32)
	return uint(v)
}

func parseInt(s string) int {
	v, _ := strconv.Atoi(s)
	return v
}
