package sources

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	sourceusecase "github.com/Sanderr30/paddling/backend/internal/usecase/sources"
	"github.com/google/uuid"
)

type response struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Slug    string    `json:"slug"`
	BaseURL string    `json:"baseUrl"`
	Active  bool      `json:"active"`
}

func toResponse(s entity.Source) response {
	return response{ID: s.ID, Name: s.Name, Slug: s.Slug, BaseURL: s.BaseURL, Active: s.Active}
}

type sourceService interface {
	List(ctx context.Context, activeOnly bool) ([]entity.Source, error)
	Create(ctx context.Context, name, slug, baseURL string) (entity.Source, error)
	Update(ctx context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error)
	SetActive(ctx context.Context, id uuid.UUID, active bool) (entity.Source, error)
}

type handler struct{ service sourceService }

func Register(mux *http.ServeMux, service sourceService, admin httpapi.Guard) {
	h := handler{service}
	mux.HandleFunc("GET /api/sources", h.list(true))
	mux.HandleFunc("GET /api/sources/all", admin(h.list(false)))
	mux.HandleFunc("POST /api/sources", admin(h.create))
	mux.HandleFunc("PUT /api/sources/{sourceId}", admin(h.update))
	mux.HandleFunc("POST /api/sources/{sourceId}/activate", admin(h.setActive(true)))
	mux.HandleFunc("POST /api/sources/{sourceId}/deactivate", admin(h.setActive(false)))
}

func (h handler) list(activeOnly bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		items, err := h.service.List(r.Context(), activeOnly)
		if err != nil {
			internalError(w, err)
			return
		}
		result := make([]response, len(items))
		for i, item := range items {
			result[i] = toResponse(item)
		}
		httpapi.JSON(w, http.StatusOK, result)
	}
}

func (h handler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Slug    string `json:"slug"`
		BaseURL string `json:"baseUrl"`
	}
	if !httpapi.Decode(w, r, &body) {
		return
	}
	s, err := h.service.Create(r.Context(), body.Name, body.Slug, body.BaseURL)
	respond(w, http.StatusCreated, s, err, uuid.Nil, body.Slug)
}

func (h handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	var body struct {
		Name    string `json:"name"`
		BaseURL string `json:"baseUrl"`
	}
	if !httpapi.Decode(w, r, &body) {
		return
	}
	s, err := h.service.Update(r.Context(), id, body.Name, body.BaseURL)
	respond(w, http.StatusOK, s, err, id, "")
}

func (h handler) setActive(active bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := readID(w, r)
		if !ok {
			return
		}
		s, err := h.service.SetActive(r.Context(), id, active)
		respond(w, http.StatusOK, s, err, id, "")
	}
}

func readID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	raw := r.PathValue("sourceId")
	id, err := uuid.Parse(raw)
	if err != nil || len(raw) != 36 {
		httpapi.Error(w, http.StatusBadRequest, "Некорректный идентификатор источника")
		return uuid.Nil, false
	}
	return id, true
}

func respond(w http.ResponseWriter, status int, s entity.Source, err error, id uuid.UUID, slug string) {
	var invalid sourceusecase.ValidationError
	switch {
	case err == nil:
		httpapi.JSON(w, status, toResponse(s))
	case errors.As(err, &invalid):
		httpapi.Error(w, http.StatusBadRequest, invalid.Error())
	case errors.Is(err, entity.ErrSourceNotFound):
		httpapi.Error(w, http.StatusNotFound, "Источник "+id.String()+" не найден")
	case errors.Is(err, entity.ErrSourceSlugUsed):
		httpapi.Error(w, http.StatusBadRequest, "Источник со slug '"+slug+"' уже существует")
	case errors.Is(err, entity.ErrSourceURLUsed):
		httpapi.Error(w, http.StatusBadRequest, "Источник с таким baseUrl уже существует")
	default:
		internalError(w, err)
	}
}

func internalError(w http.ResponseWriter, err error) {
	slog.Error("source repository failed", "error", err)
	httpapi.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}
