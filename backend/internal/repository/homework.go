package repository

import (
	"database/sql"
	"fmt"
	"time"

	"easyhomework/internal/database"
	"easyhomework/internal/model"

	"github.com/google/uuid"
)

type HomeworkRepository struct {
	db *sql.DB
}

func NewHomeworkRepository(client *database.MySQLClient) *HomeworkRepository {
	return &HomeworkRepository{
		db: client.GetDB(),
	}
}

func (r *HomeworkRepository) GetByFamilyID(familyID uuid.UUID, status, subject, date string) ([]model.Homework, error) {
	query := `
		SELECT id, title, description, subject, status, due_date, family_id, created_at, updated_at
		FROM homework
		WHERE family_id = ?
	`
	args := []interface{}{familyID}

	// 添加状态过滤
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	// 添加科目过滤
	if subject != "" {
		query += " AND subject = ?"
		args = append(args, subject)
	}

	// 添加日期过滤
	if date != "" {
		query += " AND DATE(due_date) = ?"
		args = append(args, date)
	}

	query += " ORDER BY due_date DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get homework list: %w", err)
	}
	defer rows.Close()

	var homeworks []model.Homework
	for rows.Next() {
		var hw model.Homework
		err := rows.Scan(
			&hw.ID,
			&hw.Title,
			&hw.Description,
			&hw.Subject,
			&hw.Status,
			&hw.DueDate,
			&hw.FamilyID,
			&hw.CreatedAt,
			&hw.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan homework: %w", err)
		}
		homeworks = append(homeworks, hw)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate homework: %w", err)
	}

	return homeworks, nil
}

func (r *HomeworkRepository) GetByID(id uuid.UUID) (*model.Homework, error) {
	query := `
		SELECT id, title, description, subject, status, due_date, family_id, created_at, updated_at
		FROM homework
		WHERE id = ?
	`

	var hw model.Homework
	err := r.db.QueryRow(query, id).Scan(
		&hw.ID,
		&hw.Title,
		&hw.Description,
		&hw.Subject,
		&hw.Status,
		&hw.DueDate,
		&hw.FamilyID,
		&hw.CreatedAt,
		&hw.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("homework not found")
		}
		return nil, fmt.Errorf("failed to get homework: %w", err)
	}

	return &hw, nil
}

func (r *HomeworkRepository) Create(homework *model.Homework) error {
	query := `
		INSERT INTO homework (id, title, description, subject, status, due_date, family_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`

	homework.ID = uuid.New()
	if homework.Status == "" {
		homework.Status = model.StatusPending
	}

	_, err := r.db.Exec(query,
		homework.ID,
		homework.Title,
		homework.Description,
		homework.Subject,
		homework.Status,
		homework.DueDate,
		homework.FamilyID,
	)

	if err != nil {
		return fmt.Errorf("failed to create homework: %w", err)
	}

	return nil
}

func (r *HomeworkRepository) Update(homework *model.Homework) error {
	query := `
		UPDATE homework
		SET title = ?, description = ?, subject = ?, status = ?, due_date = ?, updated_at = NOW()
		WHERE id = ?
	`

	_, err := r.db.Exec(query,
		homework.Title,
		homework.Description,
		homework.Subject,
		homework.Status,
		homework.DueDate,
		homework.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update homework: %w", err)
	}

	return nil
}

func (r *HomeworkRepository) GetTodayHomework(familyID uuid.UUID, userRole string) ([]model.Homework, error) {
	today := time.Now().Format("2006-01-02")
	query := `
		SELECT id, title, description, subject, status, due_date, family_id, created_at, updated_at
		FROM homework
		WHERE family_id = ? AND DATE(due_date) = ?
	`
	args := []interface{}{familyID, today}

	// 祖父母只看待完成的作业
	if userRole == "grandparent" {
		query += " AND status = 'pending'"
	}

	query += " ORDER BY due_date ASC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get today homework: %w", err)
	}
	defer rows.Close()

	var homeworks []model.Homework
	for rows.Next() {
		var hw model.Homework
		err := rows.Scan(
			&hw.ID,
			&hw.Title,
			&hw.Description,
			&hw.Subject,
			&hw.Status,
			&hw.DueDate,
			&hw.FamilyID,
			&hw.CreatedAt,
			&hw.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan homework: %w", err)
		}
		homeworks = append(homeworks, hw)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate homework: %w", err)
	}

	return homeworks, nil
}

// 获取作业的提交记录
func (r *HomeworkRepository) GetSubmissions(homeworkID uuid.UUID) ([]model.Submission, error) {
	query := `
		SELECT id, homework_id, user_id, status, submitted_at, created_at, updated_at
		FROM submissions
		WHERE homework_id = ?
		ORDER BY submitted_at DESC
	`

	rows, err := r.db.Query(query, homeworkID)
	if err != nil {
		return nil, fmt.Errorf("failed to get submissions: %w", err)
	}
	defer rows.Close()

	var submissions []model.Submission
	for rows.Next() {
		var sub model.Submission
		err := rows.Scan(
			&sub.ID,
			&sub.HomeworkID,
			&sub.UserID,
			&sub.Status,
			&sub.SubmittedAt,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan submission: %w", err)
		}
		submissions = append(submissions, sub)
	}

	return submissions, nil
}

// 获取作业的批改记录
func (r *HomeworkRepository) GetReviews(homeworkID uuid.UUID) ([]model.Review, error) {
	query := `
		SELECT id, homework_id, user_id, score, comment, encouragement, created_at, updated_at
		FROM reviews
		WHERE homework_id = ?
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, homeworkID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviews: %w", err)
	}
	defer rows.Close()

	var reviews []model.Review
	for rows.Next() {
		var review model.Review
		err := rows.Scan(
			&review.ID,
			&review.HomeworkID,
			&review.UserID,
			&review.Score,
			&review.Comment,
			&review.Encouragement,
			&review.CreatedAt,
			&review.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan review: %w", err)
		}
		reviews = append(reviews, review)
	}

	return reviews, nil
}

// 创建提交记录
func (r *HomeworkRepository) CreateSubmission(submission *model.Submission) error {
	query := `
		INSERT INTO submissions (id, homework_id, user_id, status, submitted_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, NOW(), NOW(), NOW())
		ON DUPLICATE KEY UPDATE status = VALUES(status), updated_at = NOW()
	`

	if submission.ID == uuid.Nil {
		submission.ID = uuid.New()
	}

	_, err := r.db.Exec(query,
		submission.ID,
		submission.HomeworkID,
		submission.UserID,
		submission.Status,
	)

	if err != nil {
		return fmt.Errorf("failed to create submission: %w", err)
	}

	return nil
}

// 创建批改记录
func (r *HomeworkRepository) CreateReview(review *model.Review) error {
	query := `
		INSERT INTO reviews (id, homework_id, user_id, score, comment, encouragement, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE score = VALUES(score), comment = VALUES(comment), encouragement = VALUES(encouragement), updated_at = NOW()
	`

	if review.ID == uuid.Nil {
		review.ID = uuid.New()
	}

	_, err := r.db.Exec(query,
		review.ID,
		review.HomeworkID,
		review.UserID,
		review.Score,
		review.Comment,
		review.Encouragement,
	)

	if err != nil {
		return fmt.Errorf("failed to create review: %w", err)
	}

	return nil
}
