package services

import (
	"context"
	"fmt"

	"github.com/deathcore1998/workout-tracker/internal/auth"
	"github.com/deathcore1998/workout-tracker/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo                UserRepository
	refreshTokenService RefreshTokenServiceInterface
	jwtSecret           string
}

func NewUserService(repo UserRepository, refreshTokenService RefreshTokenServiceInterface, jwtSecret string) *UserService {
	return &UserService{repo: repo, refreshTokenService: refreshTokenService, jwtSecret: jwtSecret}
}

func (s *UserService) Register(ctx context.Context, email, password, name string) (*models.User, error) {
	existing, err := s.repo.GetByEmail(ctx, email)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("email already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password %w", err)
	}

	user := &models.User{
		Email:    email,
		Password: string(hash),
		Name:     name,
	}

	err = s.repo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, string, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil || user == nil {
		return "", "", fmt.Errorf("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", "", fmt.Errorf("invalid credentials")
	}

	accessToken, err := auth.GenerateToken(user.ID, s.jwtSecret)
	if err != nil {
		return "", "", fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := s.refreshTokenService.Generate(ctx, user.ID)
	if err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}

	return accessToken, refreshToken, nil
}

func (s *UserService) GetByID(ctx context.Context, id int) (*models.User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *UserService) RotateRefreshToken(ctx context.Context, oldToken string) (int, string, error) {
	return s.refreshTokenService.Rotate(ctx, oldToken)
}

func (s *UserService) GenerateAccessToken(userID int) (string, error) {
	return auth.GenerateToken(userID, s.jwtSecret)
}

func (s *UserService) RevokeRefreshToken(ctx context.Context, token string) error {
	return s.refreshTokenService.Revoke(ctx, token)
}
