package password

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims описывает полезную нагрузку токена
type Claims struct {
	UserID int64  `json:"sub"`
	Role   string `json:"role,omitempty"`
	jwt.RegisteredClaims
}

func ParseAndValidateJWT(tokenStr string, jwtSecret []byte) (int64, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Проверка, что алгоритм совпадает (чтобы нельзя было подсунуть "none")
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})
	if err != nil {
		return 0, fmt.Errorf("parse token: %w", err)
	}

	// Проверим валидность
	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return 0, errors.New("invalid token claims")
	}

	// Проверим срок действия
	if claims.ExpiresAt == nil || !claims.ExpiresAt.After(time.Now()) {
		return 0, errors.New("token expired")
	}

	return claims.UserID, nil
}
