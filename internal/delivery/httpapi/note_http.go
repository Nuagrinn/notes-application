package httpapi

import (
	"context"
	"errors"
	"net/http"
	"notesapi/internal/domain"
	"notesapi/internal/usecase"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type NoteHandlers struct {
	svc usecase.NoteService
}

func NewNoteHandlers(svc usecase.NoteService) *NoteHandlers {
	return &NoteHandlers{svc: svc}
}

func (h *NoteHandlers) Register(r *gin.Engine) {
	g := r.Group("/notes")
	{
		g.POST("", h.create)
		g.GET("/:id", h.getByID)
		g.GET("", h.list)
	}
}

type createNoteRequest struct {
	Text  string `json:"text"`
	Title string `json:"title"`
}

type createNoteResponse struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
}

type getNoteResponse struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
}

type listNoteResponse struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	Title     string `json:"title"`
	CreatedAt string `json:"createdAt"`
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidTitle),
		errors.Is(err, domain.ErrInvalidText),
		errors.Is(err, domain.ErrInvalidCreatedAt):
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	case errors.Is(err, domain.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, context.DeadlineExceeded):
		c.JSON(http.StatusRequestTimeout, gin.H{"error": err.Error()})
	}
}

func (h *NoteHandlers) create(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)

	var req createNoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json: " + err.Error()})
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	id, err := h.svc.Create(ctx, req.Title, req.Text)
	if err != nil {
		writeError(c, err)
		return
	}

	n, err := h.svc.Get(ctx, id)
	if err != nil {
		writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, createNoteResponse{
		ID:        id,
		Title:     n.Title(),
		Text:      n.Text(),
		CreatedAt: n.CreatedAt().Format(time.RFC3339),
	})
}

func (h *NoteHandlers) getByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	n, err := h.svc.Get(ctx, id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, getNoteResponse{
		ID:        n.ID(),
		Title:     n.Title(),
		Text:      n.Text(),
		CreatedAt: n.CreatedAt().Format(time.RFC3339Nano),
	})
}

func (h *NoteHandlers) list(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	items, err := h.svc.List(ctx, int64(limit), int64(offset))
	if err != nil {
		writeError(c, err)
		return
	}
	resp := make([]listNoteResponse, 0, len(items))
	for _, n := range items {
		resp = append(resp, listNoteResponse{
			ID:        n.ID(),
			Title:     n.Title(),
			Text:      n.Text(),
			CreatedAt: n.CreatedAt().Format(time.RFC3339Nano),
		})
	}
	c.JSON(http.StatusOK, resp)
}
