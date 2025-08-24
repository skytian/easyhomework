package model

import (
	"time"

	"github.com/google/uuid"
)

type HomeworkStatus string

const (
	StatusPending   HomeworkStatus = "pending"
	StatusSubmitted HomeworkStatus = "submitted"
	StatusReviewed  HomeworkStatus = "reviewed"
)

type Homework struct {
	ID          uuid.UUID      `json:"id" db:"id"`
	Title       string         `json:"title" db:"title"`
	Description string         `json:"description" db:"description"`
	Subject     string         `json:"subject" db:"subject"`
	Status      HomeworkStatus `json:"status" db:"status"`
	DueDate     time.Time      `json:"due_date" db:"due_date"`
	FamilyID    uuid.UUID      `json:"family_id" db:"family_id"`
	CreatedAt   time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at" db:"updated_at"`
	Submissions []Submission   `json:"submissions,omitempty"`
	Reviews     []Review       `json:"reviews,omitempty"`
}

type Submission struct {
	ID          uuid.UUID        `json:"id" db:"id"`
	HomeworkID  uuid.UUID        `json:"homework_id" db:"homework_id"`
	UserID      uuid.UUID        `json:"user_id" db:"user_id"`
	Status      string           `json:"status" db:"status"`
	SubmittedAt time.Time        `json:"submitted_at" db:"submitted_at"`
	CreatedAt   time.Time        `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time        `json:"updated_at" db:"updated_at"`
	Attachments []FileAttachment `json:"attachments,omitempty"`
}

type FileAttachment struct {
	ID           uuid.UUID `json:"id" db:"id"`
	SubmissionID uuid.UUID `json:"submission_id" db:"submission_id"`
	Filename     string    `json:"filename" db:"filename"`
	FileURL      string    `json:"file_url" db:"file_url"`
	FileType     string    `json:"file_type" db:"file_type"`
	FileSize     int64     `json:"file_size" db:"file_size"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Review struct {
	ID            uuid.UUID `json:"id" db:"id"`
	HomeworkID    uuid.UUID `json:"homework_id" db:"homework_id"`
	UserID        uuid.UUID `json:"user_id" db:"user_id"`
	Score         int       `json:"score" db:"score"`
	Comment       string    `json:"comment" db:"comment"`
	Encouragement string    `json:"encouragement" db:"encouragement"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// 请求模型
type CreateHomeworkRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description" binding:"required"`
	Subject     string    `json:"subject" binding:"required"`
	DueDate     time.Time `json:"due_date" binding:"required"`
}

type SubmitHomeworkRequest struct {
	Status string   `json:"status" binding:"required"`
	Files  []string `json:"files"`
}

type ReviewHomeworkRequest struct {
	Score         int    `json:"score" binding:"required,min=1,max=5"`
	Comment       string `json:"comment"`
	Encouragement string `json:"encouragement"`
}
