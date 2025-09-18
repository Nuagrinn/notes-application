package postgres

import (
	"context"
	"fmt"
	"notesapi/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct{ db *pgxpool.Pool }

func NewUserRepo(db *pgxpool.Pool) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(ctx context.Context, email, hash, role string) (int64, error) {
	const errCtx = "UserRepo.Create"
	fmt.Printf("DEBUG %s: creating user with email=%q role=%q\n", errCtx, email, role)

	const q = `INSERT INTO users(email, password_hash, role) VALUES($1,$2,$3) RETURNING id`
	var id int64
	if err := r.db.QueryRow(ctx, q, email, hash, role).Scan(&id); err != nil {
		fmt.Printf("DEBUG %s: failed to create user: %v\n", errCtx, err)
		return 0, domain.ErrEmailTaken
	}

	fmt.Printf("DEBUG %s: created user with id=%d\n", errCtx, id)
	return id, nil
}

func (r *UserRepo) FindByEmail(ctx context.Context, email string) (*domain.UserRow, error) {
	const errCtx = "UserRepo.FindByEmail"
	fmt.Printf("DEBUG %s: searching for user with email=%q\n", errCtx, email)

	const q = `SELECT id, email, password_hash, role, created_at FROM users WHERE email=$1`
	var row domain.UserRow
	if err := r.db.QueryRow(ctx, q, email).Scan(&row.ID, &row.Email, &row.PasswordHash, &row.Role, &row.CreatedAt); err != nil {
		fmt.Printf("DEBUG %s: failed to find user by email: %v\n", errCtx, err)
		return nil, domain.ErrNotFound
	}

	fmt.Printf("DEBUG %s: found user id=%d email=%q role=%q\n", errCtx, row.ID, row.Email, row.Role)
	return &row, nil
}

func (r *UserRepo) FindByID(ctx context.Context, id int64) (*domain.UserRow, error) {
	const errCtx = "UserRepo.FindByID"
	fmt.Printf("DEBUG %s: searching for user with id=%d\n", errCtx, id)

	const q = `SELECT id, email, password_hash, role, created_at FROM users WHERE id=$1`
	var row domain.UserRow
	if err := r.db.QueryRow(ctx, q, id).Scan(&row.ID, &row.Email, &row.PasswordHash, &row.Role, &row.CreatedAt); err != nil {
		fmt.Printf("DEBUG %s: failed to find user by id: %v\n", errCtx, err)
		return nil, domain.ErrNotFound
	}

	fmt.Printf("DEBUG %s: found user id=%d email=%q role=%q\n", errCtx, row.ID, row.Email, row.Role)
	return &row, nil
}
