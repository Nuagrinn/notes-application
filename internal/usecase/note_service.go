package usecase

import (
	"context"
	"fmt"
	"notesapi/internal/domain"
	"notesapi/internal/infra/postgres"
	"time"
)

type NoteServiceImpl struct {
	repo *postgres.NoteRepo
}

func NewNoteService(repo *postgres.NoteRepo) NoteService {
	return &NoteServiceImpl{repo: repo}
}

func (s *NoteServiceImpl) Create(ctx context.Context, title string, text string) (int64, error) {
	n, err := domain.NewNote(title, text, time.Now())
	if err != nil {
		return 0, fmt.Errorf("NoteService: create note: %w", err)
	}

	id, err := s.repo.Save(ctx, n)
	if err != nil {
		return 0, fmt.Errorf("NoteService: repo save: %w", err)
	}

	return id, nil
}

func (s *NoteServiceImpl) Get(ctx context.Context, id int64) (*domain.Note, error) {
	n, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("NoteService: repo find: %w", err)
	}
	return n, nil
}

func (s *NoteServiceImpl) List(ctx context.Context, limit int64, offset int64) ([]domain.Note, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	ns, err := s.repo.List(ctx, limit, offset) // порядок совпадает с репозиторием
	if err != nil {
		return nil, fmt.Errorf("NoteService: repo list: %w", err)
	}
	return ns, nil
}
