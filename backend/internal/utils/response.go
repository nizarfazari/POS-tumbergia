package utils

import "github.com/gin-gonic/gin"

// JSONResponse is a standard API response wrapper.
type JSONResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// Success sends a successful JSON response.
func Success(c *gin.Context, status int, data interface{}) {
	c.JSON(status, JSONResponse{
		Success: true,
		Data:    data,
	})
}

// Error sends an error JSON response.
func Error(c *gin.Context, status int, message string) {
	c.JSON(status, JSONResponse{
		Success: false,
		Message: message,
	})
}
