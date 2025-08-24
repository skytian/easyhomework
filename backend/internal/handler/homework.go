package handler

import (
	"net/http"

	"easyhomework/internal/model"
	"easyhomework/internal/service"
	"easyhomework/pkg/utils"

	"github.com/gin-gonic/gin"
)

type HomeworkHandler struct {
	homeworkService *service.HomeworkService
}

func NewHomeworkHandler(homeworkService *service.HomeworkService) *HomeworkHandler {
	return &HomeworkHandler{
		homeworkService: homeworkService,
	}
}

func (h *HomeworkHandler) GetHomeworkList(c *gin.Context) {
	familyID, _ := c.Get("family_id")
	userRole, _ := c.Get("role")

	// 获取查询参数
	status := c.Query("status")
	subject := c.Query("subject")
	date := c.Query("date")

	familyIDStr, ok := familyID.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid family ID")
		return
	}

	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user role")
		return
	}

	homeworks, err := h.homeworkService.GetHomeworkList(familyIDStr, userRoleStr, status, subject, date)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"homeworks": homeworks})
}

func (h *HomeworkHandler) CreateHomework(c *gin.Context) {
	userRole, _ := c.Get("role")
	if userRole != "parent" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only parents can create homework")
		return
	}

	var req model.CreateHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	familyID, _ := c.Get("family_id")
	familyIDStr, ok := familyID.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid family ID")
		return
	}

	homework, err := h.homeworkService.CreateHomework(familyIDStr, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, homework)
}

func (h *HomeworkHandler) GetHomeworkDetail(c *gin.Context) {
	homeworkID := c.Param("id")
	familyID, _ := c.Get("family_id")

	familyIDStr, ok := familyID.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid family ID")
		return
	}

	homework, err := h.homeworkService.GetHomeworkDetail(homeworkID, familyIDStr)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, homework)
}

func (h *HomeworkHandler) SubmitHomework(c *gin.Context) {
	homeworkID := c.Param("id")
	userID, _ := c.Get("user_id")

	var req model.SubmitHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	submission, err := h.homeworkService.SubmitHomework(homeworkID, userIDStr, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, submission)
}

func (h *HomeworkHandler) ReviewHomework(c *gin.Context) {
	userRole, _ := c.Get("role")
	if userRole != "parent" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only parents can review homework")
		return
	}

	homeworkID := c.Param("id")
	userID, _ := c.Get("user_id")

	var req model.ReviewHomeworkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	userIDStr, ok := userID.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user ID")
		return
	}

	review, err := h.homeworkService.ReviewHomework(homeworkID, userIDStr, &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, review)
}

func (h *HomeworkHandler) GetTodayHomework(c *gin.Context) {
	familyID, _ := c.Get("family_id")
	userRole, _ := c.Get("role")

	familyIDStr, ok := familyID.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid family ID")
		return
	}

	userRoleStr, ok := userRole.(string)
	if !ok {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid user role")
		return
	}

	homeworks, err := h.homeworkService.GetTodayHomework(familyIDStr, userRoleStr)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"homeworks": homeworks})
}
