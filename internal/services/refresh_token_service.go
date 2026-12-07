package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/deathcore1998/workout-tracker/internal/models"
)

type RefreshTokenService struct {
	repo      RefreshTokenRepository
	expiresIn time.Duration
}

func NewRefreshTokenService(repo RefreshTokenRepository, expiresIn time.Duration) *RefreshTokenService {
	return &RefreshTokenService{repo: repo, expiresIn: expiresIn}
}

func (s *RefreshTokenService) Generate(ctx context.Context, userID int) (string, error) {
	raw := make([]byte, 32)
	_, err := rand.Read(raw)
	if err != nil {
		return "", fmt.Errorf("generate random: %w", err)
	}

	token := base64.URLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	tokenHash := base64.URLEncoding.EncodeToString(hash[:])

	rt := &models.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(s.expiresIn),
	}

	err = s.repo.Create(ctx, rt)
	if err != nil {
		return "", fmt.Errorf("save refresh token: %w", err)
	}
	return token, nil
}

func (s *RefreshTokenService) Validate(ctx context.Context, token string) (int, error) {
	hash := sha256.Sum256([]byte(token))
	tokenHash := base64.URLEncoding.EncodeToString(hash[:])

	rt, err := s.repo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return 0, fmt.Errorf("invalid refresh token")
	}

	if time.Now().After(rt.ExpiresAt) {
		return 0, fmt.Errorf("refresh token expired")
	}

	if rt.RevokedAt != nil {
		return 0, fmt.Errorf("refresh token revoked")
	}

	return rt.UserID, nil
}

func (s *RefreshTokenService) Revoke(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	tokenHash := base64.URLEncoding.EncodeToString(hash[:])
	return s.repo.Revoke(ctx, tokenHash)
}

func (s *RefreshTokenService) Rotate(ctx context.Context, oldToken string) (int, string, error) {
	userID, err := s.Validate(ctx, oldToken)
	if err != nil {
		return 0, "", err
	}

	err = s.Revoke(ctx, oldToken)
	if err != nil {
		return 0, "", fmt.Errorf("revoke old token: %w", err)
	}

	newToken, err := s.Generate(ctx, userID)
	if err != nil {
		return 0, "", err
	}
	return userID, newToken, nil
}
