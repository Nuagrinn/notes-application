package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"notesapi/internal/domain"
	"notesapi/internal/security/password"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthConfig struct {
	AccessTTL     time.Duration // например, 15 * time.Minute
	RefreshTTL    time.Duration // например, 30 * 24h
	JWTIssuer     string
	JWTAudience   string
	JWTSigningKey []byte // HS256
}

type authService struct {
	users   UserRepo
	refresh RefreshRepo
	cfg     AuthConfig
}

func NewAuthService(users UserRepo, refresh RefreshRepo, cfg AuthConfig) AuthService {
	return &authService{users: users, refresh: refresh, cfg: cfg}
}

func (s *authService) SignUp(ctx context.Context, email, pass string) (int64, error) {
	fmt.Printf("DEBUG signup: trying to signup with email=%q password=%q\n", email, pass)
	if len(email) < 3 || len(pass) < 8 {
		return 0, domain.ErrInvalidPassword
	}

	hash, err := password.Hash(pass, password.Default)
	if err != nil {
		return 0, fmt.Errorf("hash: %w", err)
	}
	fmt.Printf("DEBUG signup: created hash=%q\n", hash)

	id, err := s.users.Create(ctx, email, hash, "user")
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}
	fmt.Printf("DEBUG signup: created user with id=%d\n", id)
	return id, nil
}

func (s *authService) Login(ctx context.Context, email, pass string, now time.Time) (string, string, error) {
	fmt.Printf("DEBUG login: trying to login with email=%q password=%q\n", email, pass)
	row, err := s.users.FindByEmail(ctx, email)
	if err != nil || row == nil {
		fmt.Println("DEBUG login: user not found for", email, "err:", err)
		return "", "", domain.ErrBadCredentials
	}
	fmt.Printf("DEBUG login: got user id=%d email=%q hash=%q\n", row.ID, row.Email, row.PasswordHash)
	ok, err := password.Verify(pass, row.PasswordHash)
	fmt.Printf("DEBUG login: password verify result: ok=%v err=%v\n", ok, err)
	if err != nil || !ok {
		return "", "", domain.ErrBadCredentials
	}

	access, err := s.makeAccessJWT(row.ID, row.Email, row.Role, now, s.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}
	refresh, refreshHash, err := makeOpaqueRandom()
	if err != nil {
		return "", "", err
	}
	if _, err := s.refresh.Insert(ctx, row.ID, refreshHash, now.Add(s.cfg.RefreshTTL), nil); err != nil {
		return "", "", fmt.Errorf("save refresh: %w", err)
	}
	return access, refresh, nil
}

func (s *authService) Refresh(ctx context.Context, refresh string, now time.Time) (string, string, error) {
	hash := sha256b64(refresh)
	row, err := s.refresh.Find(ctx, hash)
	if err != nil || row == nil || row.Revoked || now.After(row.ExpiresAt) {
		return "", "", domain.ErrBadCredentials
	}
	// Ротация: помечаем текущий как revoked и выдаём новый с parent=row.ID
	if err := s.refresh.Revoke(ctx, row.ID); err != nil {
		return "", "", err
	}
	newAccess, err := s.makeAccessJWT(row.UserID, "", "", now, s.cfg.AccessTTL)
	if err != nil {
		return "", "", err
	}
	newRefresh, newRefreshHash, err := makeOpaqueRandom()
	if err != nil {
		return "", "", err
	}
	if _, err := s.refresh.Insert(ctx, row.UserID, newRefreshHash, now.Add(s.cfg.RefreshTTL), &row.ID); err != nil {
		return "", "", err
	}
	return newAccess, newRefresh, nil
}

func (s *authService) Logout(ctx context.Context, refresh string) error {
	hash := sha256b64(refresh)
	row, err := s.refresh.Find(ctx, hash)
	if err != nil || row == nil {
		return nil
	}
	return s.refresh.Revoke(ctx, row.ID)
}

func (s *authService) Me(ctx context.Context, userID int64) (*domain.User, error) {
	row, err := s.users.FindByID(ctx, userID)
	if err != nil || row == nil {
		return nil, domain.ErrNotFound
	}
	return &domain.User{ID: row.ID, Email: row.Email, Role: row.Role}, nil

}

func (s *authService) makeAccessJWT(uid int64, email, role string, now time.Time, ttl time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"sub":   fmt.Sprint(uid),
		"exp":   jwt.NewNumericDate(now.Add(ttl)),
		"iat":   jwt.NewNumericDate(now),
		"nbf":   jwt.NewNumericDate(now),
		"iss":   s.cfg.JWTIssuer,
		"aud":   s.cfg.JWTAudience,
		"role":  role,
		"email": email,
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(s.cfg.JWTSigningKey)
}

func makeOpaqueRandom() (token string, tokenHash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	return raw, sha256b64(raw), nil
}

func sha256b64(s string) string {
	sum := sha256.Sum256([]byte(s))
	return base64.RawStdEncoding.EncodeToString(sum[:])
}
