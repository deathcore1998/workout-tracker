package repositories

import (
	"context"
	"fmt"

	"github.com/deathcore1998/workout-tracker/internal/models"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshTokenRepository struct {
	db *pgxpool.Pool
}

func NewRefreshTokenRepository(db *pgxpool.Pool) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (repo *RefreshTokenRepository) Create(ctx context.Context, token *models.RefreshToken) error {
	query := `INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3) RETURNING id, created_at`
	row := repo.db.QueryRow(ctx, query, token.UserID, token.TokenHash, token.ExpiresAt)
	return row.Scan(&token.ID, &token.CreatedAt)
}

func (repo *RefreshTokenRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	query := `SELECT id, user_id, token_hash, expires_at, revoked_at, created_at FROM refresh_tokens WHERE token_hash = $1`
	row := repo.db.QueryRow(ctx, query, tokenHash)

	token := &models.RefreshToken{}
	var revokedAt pgtype.Timestamptz
	err := row.Scan(&token.ID, &token.UserID, &token.TokenHash, &token.ExpiresAt, &revokedAt, &token.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get by token hash: %w", err)
	}

	if revokedAt.Valid {
		token.RevokedAt = &revokedAt.Time
	}

	return token, nil
}

func (repo *RefreshTokenRepository) Revoke(ctx context.Context, tokenHash string) error {
	query := `UPDATE refresh_tokens SET	revoked_at = NOW() WHERE token_hash = $1 AND revoked_at IS NULL`

	result, err := repo.db.Exec(ctx, query, tokenHash)
	if err != nil {
		return fmt.Errorf("revoke: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("refresh token not found or already revoked")
	}
	return nil
}

func (repo *RefreshTokenRepository) DeleteExpired(ctx context.Context) error {
	query := `DELETE FROM refresh_tokens WHERE expires_at < NOW()`

	_, err := repo.db.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("delete expired refresh tokens: %w", err)
	}
	return nil
}
