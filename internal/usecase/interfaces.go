package usecase

import (
	"context"
	"notesapi/internal/domain"
	"time"
)

type NoteRepo interface {
	Save(context.Context, *domain.Note) (int64, error)
	FindByID(ctx context.Context, id int64) (*domain.Note, error)
	List(ctx context.Context, limit int64, offset int64) ([]domain.Note, error)
}

type NoteService interface {
	Create(ctx context.Context, title string, text string) (int64, error)
	Get(ctx context.Context, id int64) (*domain.Note, error)
	List(ctx context.Context, limit int64, offset int64) ([]domain.Note, error)
}

type UserRepo interface {
	Create(ctx context.Context, email, passwordHash, role string) (int64, error)
	FindByEmail(ctx context.Context, email string) (*domain.UserRow, error)
	FindByID(ctx context.Context, id int64) (*domain.UserRow, error)
}

type RefreshRepo interface {
	// Сохраняем новый refresh (hash) с parent для ротации.
	Insert(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, parentID *int64) (int64, error)
	// Находим по hash, проверяем revoke/expiry.
	Find(ctx context.Context, tokenHash string) (*domain.RefreshRow, error)
	// Помечаем токен/семейство как отозванные.
	Revoke(ctx context.Context, id int64) error
	RevokeFamily(ctx context.Context, userID int64, parentID int64) error
}

type AuthService interface {
	SignUp(ctx context.Context, email, password string) (int64, error)
	Login(ctx context.Context, email, password string, now time.Time) (access string, refresh string, err error)
	Refresh(ctx context.Context, refresh string, now time.Time) (newAccess string, newRefresh string, err error)
	Logout(ctx context.Context, refresh string) error
	Me(ctx context.Context, userID int64) (*domain.User, error)
}
