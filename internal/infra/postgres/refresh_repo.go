package postgres

import (
	"context"
	"fmt"
	"notesapi/internal/domain"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshRepo struct{ db *pgxpool.Pool }

func NewRefreshRepo(db *pgxpool.Pool) *RefreshRepo { return &RefreshRepo{db: db} }

func (r *RefreshRepo) Insert(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, parentID *int64) (int64, error) {
	const q = `INSERT INTO refresh_tokens(user_id, token_hash, expires_at, parent_id) VALUES($1,$2,$3,$4) RETURNING id`
	var id int64
	if err := r.db.QueryRow(ctx, q, userID, tokenHash, expiresAt, parentID).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert refresh: %w", err)
	}

	return id, nil
}

func (r *RefreshRepo) Find(ctx context.Context, tokenHash string) (*domain.RefreshRow, error) {
	const q = `SELECT id, user_id, token_hash, expires_at, revoked, parent_id FROM refresh_tokens WHERE token_hash=$1`
	var row domain.RefreshRow
	if err := r.db.QueryRow(ctx, q, tokenHash).Scan(&row.ID, &row.UserID, &row.TokenHash, &row.ExpiresAt, &row.Revoked, &row.ParentID); err != nil {
		return nil, err
	}

	return &row, nil

}

func (r *RefreshRepo) Revoke(ctx context.Context, id int64) error {
	const q = `UPDATE refresh_tokens SET revoked=TRUE WHERE id=$1`
	_, err := r.db.Exec(ctx, q, id)

	return err
}

func (r *RefreshRepo) RevokeFamily(ctx context.Context, userID int64, parentID int64) error {
	const q = `UPDATE refresh_tokens SET revoked=TRUE WHERE user_id=$1 AND (id=$2 OR parent_id=$2)`
	_, err := r.db.Exec(ctx, q, userID, parentID)
	return err
}
