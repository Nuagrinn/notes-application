package domain

import (
	"errors"
	"time"
	"unicode"
)

type Note struct {
	id        int64
	title     string
	text      string
	createdAt time.Time
}

var (
	ErrInvalidTitle     = errors.New("note: invalid title")
	ErrInvalidText      = errors.New("note: invalid text")
	ErrInvalidCreatedAt = errors.New("note: invalid created_at")
	ErrNotFound         = errors.New("not found")
)

// NewNote constructor:
// - title string
// - text string
// - createdAt
func NewNote(title string, text string, createdAt time.Time) (*Note, error) {
	if !validText(text) {
		return nil, ErrInvalidText
	}

	if !validTitle(title) {
		return nil, ErrInvalidTitle
	}

	if !validCreatedAt(createdAt) {
		return nil, ErrInvalidCreatedAt
	}

	return &Note{
			title:     title,
			text:      text,
			createdAt: createdAt,
		},
		nil
}

func (n *Note) ID() int64            { return n.id }
func (n *Note) Text() string         { return n.text }
func (n *Note) Title() string        { return n.title }
func (n *Note) CreatedAt() time.Time { return n.createdAt }

// SetText только ASCII
func (n *Note) SetText(text string) error {
	if !validText(text) {
		return ErrInvalidText
	}
	n.text = text
	return nil
}

// SetTitle только ASCII
func (n *Note) SetTitle(title string) error {
	if !validTitle(title) {
		return ErrInvalidTitle
	}
	n.title = title
	return nil
}

func validTitle(title string) bool {
	if title == "" || len(title) > 100 || !unicode.IsLetter([]rune(title)[0]) {
		return false
	} else {
		return true
	}
}

func validText(text string) bool {
	if text == "" || len(text) > 100 {
		return false
	} else {
		return true
	}
}

func validCreatedAt(createdAt time.Time) bool {
	if createdAt.After(time.Now()) {
		return false
	}
	return true
}

func NoteFromStorage(id int64, title string, text string, createdAt time.Time) *Note {
	return &Note{id: id, title: title, text: text, createdAt: createdAt}
}
