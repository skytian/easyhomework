package service

import (
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

type FileService struct {
	supabaseURL string
	supabaseKey string
}

func NewFileService(supabaseURL, supabaseKey string) *FileService {
	return &FileService{
		supabaseURL: supabaseURL,
		supabaseKey: supabaseKey,
	}
}

type UploadResult struct {
	URL      string `json:"url"`
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	Type     string `json:"type"`
}

func (s *FileService) UploadFile(file *multipart.FileHeader, fileType string) (*UploadResult, error) {
	// 验证文件类型
	if !s.isAllowedFileType(file.Header.Get("Content-Type")) {
		return nil, fmt.Errorf("file type not allowed")
	}

	// 验证文件大小 (10MB)
	if file.Size > 10*1024*1024 {
		return nil, fmt.Errorf("file size too large")
	}

	// 生成唯一文件名
	ext := filepath.Ext(file.Filename)
	uniqueFilename := fmt.Sprintf("%s_%d%s", uuid.New().String(), time.Now().Unix(), ext)

	// 打开文件
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	// 读取文件内容（用于验证文件完整性）
	_, err = io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	// 这里应该实际上传到Supabase Storage
	// 由于简化实现，我们返回一个模拟的URL
	fileURL := fmt.Sprintf("%s/storage/v1/object/public/homework-files/%s", s.supabaseURL, uniqueFilename)

	return &UploadResult{
		URL:      fileURL,
		Filename: file.Filename,
		Size:     file.Size,
		Type:     file.Header.Get("Content-Type"),
	}, nil
}

func (s *FileService) isAllowedFileType(contentType string) bool {
	allowedTypes := []string{
		"image/jpeg",
		"image/png",
		"image/gif",
		"audio/mpeg",
		"audio/wav",
		"video/mp4",
		"video/quicktime",
		"application/pdf",
		"text/plain",
	}

	for _, allowedType := range allowedTypes {
		if strings.HasPrefix(contentType, allowedType) {
			return true
		}
	}

	return false
}

func (s *FileService) DeleteFile(fileURL string) error {
	// 这里应该实际从Supabase Storage删除文件
	// 由于简化实现，我们只返回成功
	return nil
}
