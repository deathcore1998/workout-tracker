package services

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/deathcore1998/workout-tracker/internal/models"
)

type mockRefreshTokenRepository struct {
	tokens map[string]*models.RefreshToken
	nextID int
}

func newMockRefreshTokenRepository() *mockRefreshTokenRepository {
	return &mockRefreshTokenRepository{tokens: make(map[string]*models.RefreshToken), nextID: 1}
}

func (mock *mockRefreshTokenRepository) Create(ctx context.Context, token *models.RefreshToken) error {
	token.ID = mock.nextID
	mock.nextID++
	mock.tokens[token.TokenHash] = token
	return nil
}

func (mock *mockRefreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	value, ok := mock.tokens[tokenHash]
	if !ok {
		return nil, fmt.Errorf("token not found")
	}
	return value, nil
}

func (mock *mockRefreshTokenRepository) Revoke(ctx context.Context, tokenHash string) error {
	token, ok := mock.tokens[tokenHash]
	if !ok || token.RevokedAt != nil {
		return nil
	}
	now := time.Now()
	token.RevokedAt = &now
	return nil
}

func (m *mockRefreshTokenRepository) DeleteExpired(ctx context.Context) error {
	return nil
}

func setupRefreshTokenService(t *testing.T) (*mockRefreshTokenRepository, *RefreshTokenService) {
	t.Helper()

	repo := newMockRefreshTokenRepository()
	service := NewRefreshTokenService(repo, 30*24*time.Hour)

	return repo, service
}

// Tests
func TestRefreshTokenService_Generate(t *testing.T) {
	repo, service := setupRefreshTokenService(t)

	token, err := service.Generate(context.Background(), 1)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	if token == "" {
		t.Error("expected token, got empty string")
	}

	tokensCount := len(repo.tokens)
	if tokensCount != 1 {
		t.Errorf("expected 1 token in repo, got %d", tokensCount)
	}
}

func TestRefreshTokenService_Validate(t *testing.T) {
	_, service := setupRefreshTokenService(t)

	token, err := service.Generate(context.Background(), 1)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	userID, err := service.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if userID != 1 {
		t.Errorf("expected userID 1, got %d", userID)
	}
}

func TestRefreshTokenService_Revoke(t *testing.T) {
	_, service := setupRefreshTokenService(t)

	token, err := service.Generate(context.Background(), 1)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	err = service.Revoke(context.Background(), token)
	if err != nil {
		t.Fatalf("Revoke failed: %v", err)
	}

	_, err = service.Validate(context.Background(), token)
	if err == nil {
		t.Error("expected error for revoked token, got nil")
	}
}

func TestRefreshTokenService_Rotate(t *testing.T) {
	_, service := setupRefreshTokenService(t)

	oldToken, err := service.Generate(context.Background(), 1)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	userID, newToken, err := service.Rotate(context.Background(), oldToken)
	if err != nil {
		t.Fatalf("Rotate failed: %v", err)
	}

	if userID != 1 {
		t.Errorf("expected userID 1, got %d", userID)
	}

	if newToken == "" {
		t.Error("expected new token, got empty string")
	}

	_, err = service.Validate(context.Background(), oldToken)
	if err == nil {
		t.Error("expected error for old token, got nil")
	}

	_, err = service.Validate(context.Background(), newToken)
	if err != nil {
		t.Errorf("expected new token to be valid, got error: %v", err)
	}
}

func TestRefreshTokenService_Validate_Invalid(t *testing.T) {
	_, service := setupRefreshTokenService(t)

	_, err := service.Validate(context.Background(), "invalid-token")
	if err == nil {
		t.Error("expected error for invalid token, got nil")
	}
}
