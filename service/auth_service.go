package service

import (
	"errors"
	"spotsync/dto"
	"spotsync/models"
	"spotsync/repository"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid email or password")

type AuthService interface {
	RegisterUser(req dto.RegisterRequest) (*dto.UserResponse, error)
	LoginUser(req dto.LoginRequest) (*dto.LoginResponseData, error)
}

type authService struct {
	repo       repository.UserRepository
	jwtService JWTService
}

func NewAuthService(repo repository.UserRepository, jwtService JWTService) AuthService {
	return &authService{repo: repo, jwtService: jwtService}
}

func (s *authService) RegisterUser(req dto.RegisterRequest) (*dto.UserResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return nil, err
	}

	role := "driver"
	if req.Role != "" {
		role = req.Role
	}

	user := models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hash),
		Role:     role,
	}

	if err := s.repo.CreateUser(&user); err != nil {
		return nil, err
	}

	return &dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *authService) LoginUser(req dto.LoginRequest) (*dto.LoginResponseData, error) {
	user, err := s.repo.GetUserByEmail(req.Email)
	if err != nil || user == nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	token, err := s.jwtService.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &dto.LoginResponseData{
		Token: token,
		User: dto.UserResponse{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z"),
			UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z"),
		},
	}, nil
}
