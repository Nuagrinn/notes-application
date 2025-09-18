package postgres

import (
	"context"
	"fmt"
	"notesapi/internal/domain"
	"os"
	"testing"
	"time"

	"github.com/joho/godotenv"
)

func TestMain(m *testing.M) {
	if err := godotenv.Load(".env.test"); err != nil {
		fmt.Println("cannot load .env.test:", err)
	}
	fmt.Println("TEST_DATABASE_URL =", os.Getenv("TEST_DATABASE_URL"))
	os.Exit(m.Run())
}

func TestProductRepo_Save_Find_List(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := NewPool(ctx, dsn)
	if err != nil {
		t.Fatalf("db connect: %v", err)
	}
	defer pool.Close()

	// truncate
	if _, err := pool.Exec(ctx, `TRUNCATE notes RESTART IDENTITY`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	repo := NewNoteRepo(pool)

	n, _ := domain.NewNote("Phone", "99900", time.Now())
	id, err := repo.Save(ctx, n)
	if err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := repo.FindByID(ctx, id)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.Title() != "Phone" || got.Text() != "99900" {
		t.Fatalf("mismatch")
	}

	list, err := repo.List(ctx, 10, 0)
	if err != nil || len(list) != 1 {
		t.Fatalf("list: %v, len=%d", err, len(list))
	}
}
