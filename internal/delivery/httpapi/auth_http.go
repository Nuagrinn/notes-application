package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"notesapi/internal/domain"
	"notesapi/internal/security/password"
	"notesapi/internal/usecase"
	"time"

	"github.com/gin-gonic/gin"
)

type AuthHandlers struct {
	svc       usecase.AuthService
	cfg       CookieConfig
	jwtSecret []byte
}

type CookieConfig struct {
	Domain      string
	Secure      bool
	AccessName  string
	RefreshName string
	AccessTTL   time.Duration
	RefreshTTL  time.Duration
}

func NewAuthHandlers(svc usecase.AuthService, cfg CookieConfig, jwtSecret []byte) *AuthHandlers {
	return &AuthHandlers{svc: svc, cfg: cfg, jwtSecret: jwtSecret}
}

func (h *AuthHandlers) Register(r *gin.Engine) {
	r.POST("/auth/signup", h.signup)
	r.POST("/auth/login", h.login)
	r.POST("/auth/refresh", h.refresh)
	r.POST("/auth/logout", h.logout)
	r.GET("/me", h.authn(), h.me) // под middleware
}

type signupReq struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required,min=8"`
}
type loginReq signupReq

func (h *AuthHandlers) signup(c *gin.Context) {
	const errCtx = "AuthHandlers.signup"
	fmt.Printf("DEBUG %s: received signup request from %s\n", errCtx, c.ClientIP())

	var req signupReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("DEBUG %s: failed to bind JSON: %v\n", errCtx, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	fmt.Printf("DEBUG %s: parsed request - email=%q password_length=%d\n", errCtx, req.Email, len(req.Password))

	if _, err := h.svc.SignUp(c.Request.Context(), req.Email, req.Password); err != nil {
		fmt.Printf("DEBUG %s: signup service returned error: %v\n", errCtx, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	fmt.Printf("DEBUG %s: signup successful\n", errCtx)
	c.Status(http.StatusCreated)
}

func (h *AuthHandlers) login(c *gin.Context) {
	const errCtx = "AuthHandlers.login"
	fmt.Printf("DEBUG %s: received login request from %s\n", errCtx, c.ClientIP())

	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fmt.Printf("DEBUG %s: failed to bind JSON: %v\n", errCtx, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	fmt.Printf("DEBUG %s: parsed request - email=%q password_length=%d\n", errCtx, req.Email, len(req.Password))

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	access, refresh, err := h.svc.Login(ctx, req.Email, req.Password, time.Now())
	if err != nil {
		fmt.Printf("DEBUG %s: login service returned error: %v\n", errCtx, err)
		if errors.Is(err, domain.ErrBadCredentials) {
			fmt.Printf("DEBUG %s: returning bad credentials error\n", errCtx)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "bad credentials"})
			return
		}
		fmt.Printf("DEBUG %s: returning internal server error\n", errCtx)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal"})
		return
	}

	fmt.Printf("DEBUG %s: login successful, setting cookies\n", errCtx)
	h.setCookies(c, access, refresh)
	c.Status(http.StatusOK)
}

func (h *AuthHandlers) refresh(c *gin.Context) {
	rval, err := c.Cookie(h.cfg.RefreshName)
	if err != nil || rval == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "no refresh"})
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Second)
	defer cancel()

	newAccess, newRefresh, err := h.svc.Refresh(ctx, rval, time.Now())
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid refresh"})
		return
	}

	h.setCookies(c, newAccess, newRefresh)
	c.Status(http.StatusOK)
}

func (h *AuthHandlers) logout(c *gin.Context) {
	if val, err := c.Cookie(h.cfg.RefreshName); err == nil && val != "" {
		_ = h.svc.Logout(c.Request.Context(), val)
	}

	h.clearCookies(c)
	c.Status(http.StatusOK)
}

func (h *AuthHandlers) me(c *gin.Context) {
	uid := c.GetInt64("user_id")
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	u, err := h.svc.Me(ctx, uid)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"id": u.ID, "email": u.Email, "role": u.Role})
}

func (h *AuthHandlers) authn() gin.HandlerFunc {
	return func(c *gin.Context) {
		access, _ := c.Cookie(h.cfg.AccessName)
		if access == "" {
			// поддержим Authorization: Bearer <token>
			if hdr := c.GetHeader("Authorization"); len(hdr) > 7 && hdr[:7] == "Bearer " {
				access = hdr[7:]
			}
		}
		if access == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "no access token"})
			return
		}
		uid, err := password.ParseAndValidateJWT(access, h.jwtSecret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			return
		}

		c.Set("user_id", uid)
		c.Next()
	}
}

func (h *AuthHandlers) setCookies(c *gin.Context, access, refresh string) {
	// Access — короткоживущий
	httpOnly := true
	sameSite := http.SameSiteLaxMode
	c.SetCookie(h.cfg.AccessName, access, int(h.cfg.AccessTTL.Seconds()), "/", h.cfg.Domain, h.cfg.Secure, httpOnly)
	// Refresh — длинный, Strict
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie(h.cfg.RefreshName, refresh, int(h.cfg.RefreshTTL.Seconds()), "/", h.cfg.Domain, h.cfg.Secure, httpOnly)
	// вернуть режим по умолчанию
	c.SetSameSite(sameSite)

}

func (h *AuthHandlers) clearCookies(c *gin.Context) {
	for _, name := range []string{h.cfg.AccessName, h.cfg.RefreshName} {
		c.SetCookie(name, "", -1, "/", h.cfg.Domain, h.cfg.Secure, true)
	}
}
