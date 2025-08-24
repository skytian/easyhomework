package handler

import (
	"net/http"

	"easyhomework/internal/service"
	"easyhomework/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AIHandler struct {
	aiService *service.AIService
}

func NewAIHandler(aiService *service.AIService) *AIHandler {
	return &AIHandler{
		aiService: aiService,
	}
}

func (h *AIHandler) GenerateHomework(c *gin.Context) {
	// 验证用户权限
	userRole, _ := c.Get("role")
	if userRole != "parent" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only parents can generate homework")
		return
	}

	var req service.GenerateHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	if req.Message == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Message is required")
		return
	}

	response, err := h.aiService.GenerateHomework(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, response)
}

func (h *AIHandler) AnalyzeHomework(c *gin.Context) {
	// 验证用户权限
	userRole, _ := c.Get("role")
	if userRole != "parent" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only parents can analyze homework")
		return
	}

	type AnalyzeRequest struct {
		Content string `json:"content" binding:"required"`
	}

	var req AnalyzeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	analysis, err := h.aiService.AnalyzeHomework(req.Content)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, analysis)
}
