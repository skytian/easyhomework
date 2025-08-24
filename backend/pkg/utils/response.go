package utils

import (
	"net/http"

	"easyhomework/internal/model"

	"github.com/gin-gonic/gin"
)

func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, model.SuccessResponse{
		Success: true,
		Message: "Success",
		Data:    data,
	})
}

func ErrorResponse(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, model.ErrorResponse{
		Success: false,
		Message: "Error",
		Error:   message,
	})
}

func ValidationErrorResponse(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, model.ErrorResponse{
		Success: false,
		Message: "Validation Error",
		Error:   err.Error(),
	})
}
