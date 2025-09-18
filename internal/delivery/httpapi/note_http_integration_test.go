package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"notesapi/internal/infra/postgres"
	"notesapi/internal/usecase"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func mustPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	return pool
}

func truncateNotes(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := pool.Exec(ctx, `TRUNCATE notes RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate notes: %v", err)
	}
}

func TestNoteHTTP_Create_Get_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	pool := mustPool(t)
	truncateNotes(t, pool)

	// Конструируем реальный сервис
	repo := postgres.NewNoteRepo(pool) // если у тебя сигнатура ожидает *pgxpool.Pool — передай pool.Pool
	svc := usecase.NewNoteService(repo)

	// Поднимаем Gin и регистрируем хендлеры
	r := gin.New()
	r.Use(gin.Recovery())
	NewNoteHandlers(svc).Register(r)

	srv := httptest.NewServer(r)
	defer srv.Close()

	// 1) POST /notes
	reqBody := `{"title":"Phone","text":"99900"}`
	resp, err := http.Post(srv.URL+"/notes", "application/json", strings.NewReader(reqBody))
	if err != nil {
		t.Fatalf("post /notes: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /notes: want 201, got %d", resp.StatusCode)
	}
	var created struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Text      string `json:"text"`
		CreatedAt string `json:"createdAt"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.ID <= 0 || created.Title != "Phone" || created.Text != "99900" {
		t.Fatalf("created mismatch: %+v", created)
	}

	// 2) GET /notes/{id}
	r2, err := http.Get(srv.URL + "/notes/" + strconv.Itoa(int(created.ID)))
	if err != nil {
		t.Fatalf("get /notes/{id}: %v", err)
	}
	defer r2.Body.Close()
	if r2.StatusCode != http.StatusOK {
		t.Fatalf("GET /notes/{id}: want 200, got %d", r2.StatusCode)
	}
	var got struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Text      string `json:"text"`
		CreatedAt string `json:"createdAt"`
	}
	if err := json.NewDecoder(r2.Body).Decode(&got); err != nil {
		t.Fatalf("decode get: %v", err)
	}
	if got.ID != created.ID || got.Title != "Phone" || got.Text != "99900" {
		t.Fatalf("get mismatch: %+v", got)
	}

	// 3) GET /notes?limit=10&offset=0
	r3, err := http.Get(srv.URL + "/notes?limit=10&offset=0")
	if err != nil {
		t.Fatalf("list /notes: %v", err)
	}
	defer r3.Body.Close()
	if r3.StatusCode != http.StatusOK {
		t.Fatalf("GET /notes list: want 200, got %d", r3.StatusCode)
	}
	var list []struct {
		ID        int64  `json:"id"`
		Title     string `json:"title"`
		Text      string `json:"text"`
		CreatedAt string `json:"createdAt"`
	}
	if err := json.NewDecoder(r3.Body).Decode(&list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("list length: want 1, got %d", len(list))
	}

	// 4) GET /notes/{id} not found
	r4, err := http.Get(srv.URL + "/notes/999999")
	if err != nil {
		t.Fatalf("get /notes/999999: %v", err)
	}
	defer r4.Body.Close()
	if r4.StatusCode != http.StatusNotFound {
		t.Fatalf("GET not found: want 404, got %d", r4.StatusCode)
	}
}
