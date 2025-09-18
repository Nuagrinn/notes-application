package domain

import (
	"errors"
	"time"
)

var (
	ErrInvalidEmail    = errors.New("user: invalid email")
	ErrInvalidPassword = errors.New("user: invalid password")
	ErrEmailTaken      = errors.New("user: email already taken")
	ErrBadCredentials  = errors.New("auth: bad credentials")
)

type User struct {
	ID    int64
	Email string
	Role  string
}

type UserRow struct {
	ID           int64
	Email        string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
}

type RefreshRow struct {
	ID        int64
	UserID    int64
	TokenHash string
	ExpiresAt time.Time
	Revoked   bool
	ParentID  *int64
}
