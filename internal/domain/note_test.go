package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewNote(t *testing.T) {
	tests := []struct {
		name      string
		title     string
		text      string
		createdAt time.Time
		wantErr   error
	}{
		{"Valid", "aaa", "bbbbbbb", time.Now(), nil},
		{"InvalidTitle", "11aaaa", "bbbbbbbb", time.Now(), ErrInvalidTitle},
		{"InvalidText", "aaaaaaa", "", time.Now(), ErrInvalidText},
		{"InvalidCreatedAt", "aaaa", "abc", time.Now().Add(time.Minute), ErrInvalidCreatedAt},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, err := NewNote(tt.title, tt.text, tt.createdAt)
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("unexpected err: %v", err)
				}
				if n == nil {
					t.Fatalf("got nil note on success")
				}
				if n.CreatedAt().IsZero() {
					t.Fatalf("CreatedAt must be set")
				}
				return
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("want %v, got %v", tt.wantErr, err)
			}
			if n != nil {
				t.Fatalf("expected nil note on error, got: %+v", n)
			}
		})
	}
}
