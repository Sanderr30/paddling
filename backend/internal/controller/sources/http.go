package sources

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/google/uuid"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/Sanderr30/paddling/backend/internal/validation"
)

type response struct {
	ID      uuid.UUID `json:"id"`
	Name    string    `json:"name"`
	Slug    string    `json:"slug"`
	BaseURL string    `json:"baseUrl"`
	Active  bool      `json:"active"`
}

func toResponse(source entity.Source) response {
	return response{
		ID:      source.ID,
		Name:    source.Name,
		Slug:    source.Slug,
		BaseURL: source.BaseURL,
		Active:  source.Active,
	}
}

type sourceService interface {
	List(ctx context.Context, activeOnly bool) ([]entity.Source, error)
	Create(ctx context.Context, name, slug, baseURL string) (entity.Source, error)
	Update(ctx context.Context, id uuid.UUID, name, baseURL string) (entity.Source, error)
	SetActive(ctx context.Context, id uuid.UUID, active bool) (entity.Source, error)
}

type handler struct {
	service sourceService
}

func Register(mux *http.ServeMux, service sourceService, admin httpapi.Guard) {
	h := handler{service: service}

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

	source, err := h.service.Create(r.Context(), body.Name, body.Slug, body.BaseURL)
	respond(w, http.StatusCreated, source, err, uuid.Nil, body.Slug)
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

	source, err := h.service.Update(r.Context(), id, body.Name, body.BaseURL)
	respond(w, http.StatusOK, source, err, id, "")
}

func (h handler) setActive(active bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := readID(w, r)
		if !ok {
			return
		}

		source, err := h.service.SetActive(r.Context(), id, active)
		respond(w, http.StatusOK, source, err, id, "")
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

func respond(w http.ResponseWriter, status int, source entity.Source, err error, id uuid.UUID, slug string) {
	var problems validation.Problems

	switch {
	case err == nil:
		httpapi.JSON(w, status, toResponse(source))
	case errors.As(err, &problems):
		httpapi.Error(w, http.StatusBadRequest, httpapi.ValidationMessage(problems))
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
