package handler

import (
	"net/http"

	"easyhomework/internal/service"
	"easyhomework/pkg/utils"

	"github.com/gin-gonic/gin"
)

type FileHandler struct {
	fileService *service.FileService
}

func NewFileHandler(fileService *service.FileService) *FileHandler {
	return &FileHandler{
		fileService: fileService,
	}
}

func (h *FileHandler) UploadFile(c *gin.Context) {
	// 获取上传的文件
	file, err := c.FormFile("file")
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "No file uploaded")
		return
	}

	// 获取文件类型参数
	fileType := c.PostForm("type")
	if fileType == "" {
		fileType = "homework"
	}

	// 上传文件
	result, err := h.fileService.UploadFile(file, fileType)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SuccessResponse(c, result)
}

func (h *FileHandler) DeleteFile(c *gin.Context) {
	fileURL := c.Query("url")
	if fileURL == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "File URL is required")
		return
	}

	err := h.fileService.DeleteFile(fileURL)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, gin.H{"message": "File deleted successfully"})
}
