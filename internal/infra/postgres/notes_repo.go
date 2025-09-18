package postgres

import (
	"context"
	"fmt"
	"notesapi/internal/domain"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type NoteRepo struct {
	pool *pgxpool.Pool
}

func NewNoteRepo(pool *pgxpool.Pool) *NoteRepo {
	return &NoteRepo{pool: pool}
}

func (r *NoteRepo) Save(ctx context.Context, n *domain.Note) (int64, error) {
	const q = `
				INSERT INTO notes (title, text, created_at)
				values ($1, $2, $3)
				returning id;`
	createdAt := n.CreatedAt()
	if createdAt.IsZero() {
		createdAt = time.Now()
	}

	var id int64
	if err := r.pool.QueryRow(ctx, q, n.Title(), n.Text(), createdAt).Scan(&id); err != nil {
		return 0, fmt.Errorf("failed to save note: %w", err)
	}
	return id, nil
}

func (r *NoteRepo) FindByID(ctx context.Context, id int64) (*domain.Note, error) {
	const q = `
		SELECT id, title, text, created_at
		FROM notes
		WHERE id = $1;
	`

	var (
		_nid    int64
		title   string
		text    string
		created time.Time
	)

	err := r.pool.QueryRow(ctx, q, id).Scan(&_nid, &title, &text, &created)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("postgres: error finding note by id: %w", err)
	}

	nr := domain.NoteFromStorage(_nid, title, text, created)

	return nr, nil
}

func (r *NoteRepo) List(ctx context.Context, limit int64, offset int64) ([]domain.Note, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	const q = `
		SELECT id, title, text, created_at
		FROM notes
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2;
	`

	rows, err := r.pool.Query(ctx, q, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("postgres: error listing notes: %w", err)
	}
	defer rows.Close()

	out := make([]domain.Note, 0, limit)
	for rows.Next() {
		var (
			_nid    int64
			title   string
			text    string
			created time.Time
		)
		if err := rows.Scan(&_nid, &title, &text, &created); err != nil {
			return nil, fmt.Errorf("postgres: error listing scan: %w", err)
		}
		nr := domain.NoteFromStorage(_nid, title, text, created)
		out = append(out, *nr)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: error listing rows: %w", err)
	}
	return out, nil
}
