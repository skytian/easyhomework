package service

import (
	"fmt"

	"easyhomework/internal/model"
	"easyhomework/internal/repository"
	"easyhomework/pkg/jwt"

	"github.com/google/uuid"
)

type AuthService struct {
	userRepo   *repository.UserRepository
	familyRepo *repository.FamilyRepository
	jwtSecret  string
}

func NewAuthService(userRepo *repository.UserRepository, familyRepo *repository.FamilyRepository, jwtSecret string) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		familyRepo: familyRepo,
		jwtSecret:  jwtSecret,
	}
}

func (s *AuthService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	// 验证验证码（这里简化处理，实际应该验证真实的验证码）
	if req.Code != "123456" {
		return nil, fmt.Errorf("invalid verification code")
	}

	// 查找用户
	user, err := s.userRepo.GetByPhone(req.Phone)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// 查找家庭信息
	family, err := s.familyRepo.GetByID(user.FamilyID)
	if err != nil {
		return nil, fmt.Errorf("family not found: %w", err)
	}

	// 生成JWT token
	token, err := jwt.GenerateToken(user.ID, user.FamilyID, string(user.Role), s.jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &model.LoginResponse{
		Token:  token,
		User:   *user,
		Family: *family,
	}, nil
}

func (s *AuthService) GetCurrentUser(userID uuid.UUID) (*model.User, *model.Family, error) {
	// 获取用户信息
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, nil, fmt.Errorf("user not found: %w", err)
	}

	// 获取家庭信息
	family, err := s.familyRepo.GetByID(user.FamilyID)
	if err != nil {
		return nil, nil, fmt.Errorf("family not found: %w", err)
	}

	return user, family, nil
}

func (s *AuthService) ValidateToken(tokenString string) (*jwt.Claims, error) {
	return jwt.ParseToken(tokenString, s.jwtSecret)
}
