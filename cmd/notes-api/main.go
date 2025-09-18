package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"notesapi/internal/delivery/httpapi"
	"notesapi/internal/infra/postgres"
	"notesapi/internal/usecase"
	"os"
	"os/signal"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required, e.g. postgres://user:pass@localhost:5432/app?sslmode=disable")
	}

	accessKey := []byte(os.Getenv("JWT_ACCESS_KEY")) // секрет HS256
	if len(accessKey) == 0 {
		log.Fatal("JWT_ACCESS_KEY is required")
	}

	authCfg := usecase.AuthConfig{
		AccessTTL:     15 * time.Minute,
		RefreshTTL:    30 * 24 * time.Hour,
		JWTIssuer:     "product-api",
		JWTAudience:   "product-client",
		JWTSigningKey: accessKey,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	noteRepo := postgres.NewNoteRepo(pool)
	userRepo := postgres.NewUserRepo(pool)
	rtRepo := postgres.NewRefreshRepo(pool)

	authSvc := usecase.NewAuthService(userRepo, rtRepo, authCfg)
	svc := usecase.NewNoteService(noteRepo)

	r := gin.Default()
	r.Use(gin.Logger(), gin.Recovery())

	httpapi.NewAuthHandlers(authSvc, httpapi.CookieConfig{
		Domain:      "",
		Secure:      false,
		AccessName:  "access_token",
		RefreshName: "refresh_token",
		AccessTTL:   authCfg.AccessTTL,
		RefreshTTL:  authCfg.RefreshTTL,
	}, accessKey).Register(r)
	httpapi.NewNoteHandlers(svc).Register(r)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("server listening at %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	log.Printf("product-api started")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	<-sig

	shCtx, shCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shCancel()
	if err := srv.Shutdown(shCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}

	log.Println("shutting down")

}
