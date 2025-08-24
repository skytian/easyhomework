package service

import (
	"fmt"

	"easyhomework/internal/model"
	"easyhomework/internal/repository"

	"github.com/google/uuid"
)

type HomeworkService struct {
	homeworkRepo *repository.HomeworkRepository
	userRepo     *repository.UserRepository
}

func NewHomeworkService(homeworkRepo *repository.HomeworkRepository, userRepo *repository.UserRepository) *HomeworkService {
	return &HomeworkService{
		homeworkRepo: homeworkRepo,
		userRepo:     userRepo,
	}
}

func (s *HomeworkService) GetHomeworkList(familyIDStr, userRole, status, subject, date string) ([]model.Homework, error) {
	familyID, err := uuid.Parse(familyIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid family ID: %w", err)
	}

	return s.homeworkRepo.GetByFamilyID(familyID, status, subject, date)
}

func (s *HomeworkService) CreateHomework(familyIDStr string, req *model.CreateHomeworkRequest) (*model.Homework, error) {
	familyID, err := uuid.Parse(familyIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid family ID: %w", err)
	}

	homework := &model.Homework{
		Title:       req.Title,
		Description: req.Description,
		Subject:     req.Subject,
		DueDate:     req.DueDate,
		FamilyID:    familyID,
		Status:      model.StatusPending,
	}

	err = s.homeworkRepo.Create(homework)
	if err != nil {
		return nil, fmt.Errorf("failed to create homework: %w", err)
	}

	return homework, nil
}

func (s *HomeworkService) GetHomeworkDetail(homeworkIDStr, familyIDStr string) (*model.Homework, error) {
	homeworkID, err := uuid.Parse(homeworkIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid homework ID: %w", err)
	}

	familyID, err := uuid.Parse(familyIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid family ID: %w", err)
	}

	// 获取作业基本信息
	homework, err := s.homeworkRepo.GetByID(homeworkID)
	if err != nil {
		return nil, fmt.Errorf("homework not found: %w", err)
	}

	// 验证作业属于该家庭
	if homework.FamilyID != familyID {
		return nil, fmt.Errorf("homework not found")
	}

	// 获取提交记录
	submissions, err := s.homeworkRepo.GetSubmissions(homeworkID)
	if err != nil {
		return nil, fmt.Errorf("failed to get submissions: %w", err)
	}
	homework.Submissions = submissions

	// 获取批改记录
	reviews, err := s.homeworkRepo.GetReviews(homeworkID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reviews: %w", err)
	}
	homework.Reviews = reviews

	return homework, nil
}

func (s *HomeworkService) SubmitHomework(homeworkIDStr, userIDStr string, req *model.SubmitHomeworkRequest) (*model.Submission, error) {
	homeworkID, err := uuid.Parse(homeworkIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid homework ID: %w", err)
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// 验证作业存在
	homework, err := s.homeworkRepo.GetByID(homeworkID)
	if err != nil {
		return nil, fmt.Errorf("homework not found: %w", err)
	}

	// 验证用户属于该家庭
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if user.FamilyID != homework.FamilyID {
		return nil, fmt.Errorf("permission denied")
	}

	// 创建提交记录
	submission := &model.Submission{
		HomeworkID: homeworkID,
		UserID:     userID,
		Status:     req.Status,
	}

	err = s.homeworkRepo.CreateSubmission(submission)
	if err != nil {
		return nil, fmt.Errorf("failed to create submission: %w", err)
	}

	// 更新作业状态为已提交
	homework.Status = model.StatusSubmitted
	err = s.homeworkRepo.Update(homework)
	if err != nil {
		return nil, fmt.Errorf("failed to update homework status: %w", err)
	}

	return submission, nil
}

func (s *HomeworkService) ReviewHomework(homeworkIDStr, userIDStr string, req *model.ReviewHomeworkRequest) (*model.Review, error) {
	homeworkID, err := uuid.Parse(homeworkIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid homework ID: %w", err)
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID: %w", err)
	}

	// 验证作业存在
	homework, err := s.homeworkRepo.GetByID(homeworkID)
	if err != nil {
		return nil, fmt.Errorf("homework not found: %w", err)
	}

	// 验证用户是父母角色且属于该家庭
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	if user.Role != model.RoleParent {
		return nil, fmt.Errorf("only parents can review homework")
	}

	if user.FamilyID != homework.FamilyID {
		return nil, fmt.Errorf("permission denied")
	}

	// 创建批改记录
	review := &model.Review{
		HomeworkID:    homeworkID,
		UserID:        userID,
		Score:         req.Score,
		Comment:       req.Comment,
		Encouragement: req.Encouragement,
	}

	err = s.homeworkRepo.CreateReview(review)
	if err != nil {
		return nil, fmt.Errorf("failed to create review: %w", err)
	}

	// 更新作业状态为已批改
	homework.Status = model.StatusReviewed
	err = s.homeworkRepo.Update(homework)
	if err != nil {
		return nil, fmt.Errorf("failed to update homework status: %w", err)
	}

	return review, nil
}

func (s *HomeworkService) GetTodayHomework(familyIDStr, userRole string) ([]model.Homework, error) {
	familyID, err := uuid.Parse(familyIDStr)
	if err != nil {
		return nil, fmt.Errorf("invalid family ID: %w", err)
	}

	return s.homeworkRepo.GetTodayHomework(familyID, userRole)
}
