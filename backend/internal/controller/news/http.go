package news

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	newsusecase "github.com/Sanderr30/paddling/backend/internal/usecase/news"
	"github.com/google/uuid"
	"time"
)

type handler struct{ news *newsusecase.Service }

type newsResponse struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	URL         string    `json:"url"`
	Category    string    `json:"category"`
	PublishedAt time.Time `json:"publishedAt"`
	Summary     string    `json:"summary"`
	ImageURL    *string   `json:"imageUrl"`
	Published   bool      `json:"published"`
}

func response(v entity.News) newsResponse {
	return newsResponse{ID: v.ID, Title: v.Title, URL: v.URL, Category: strings.ToLower(v.Category), PublishedAt: v.PublishedAt,
		Summary: v.Summary, ImageURL: v.ImageURL, Published: v.Published}
}

func Register(mux *http.ServeMux, service *newsusecase.Service, admin, parser httpapi.Guard) {
	h := handler{news: service}
	mux.HandleFunc("GET /api/news", h.list(false))
	mux.HandleFunc("GET /api/news/all", admin(h.list(true)))
	mux.HandleFunc("POST /api/news", parser(h.ingest))
	mux.HandleFunc("PUT /api/news/{id}", admin(h.update))
	mux.HandleFunc("POST /api/news/{id}/publish", admin(h.publish(true)))
	mux.HandleFunc("POST /api/news/{id}/unpublish", admin(h.publish(false)))
}

func (h handler) list(all bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit, err := queryInt(q.Get("limit"), 20)
		if err != nil {
			writeError(w, newsusecase.InvalidLimit)
			return
		}
		offset, err := queryInt(q.Get("offset"), 0)
		if err != nil {
			writeError(w, newsusecase.InvalidOffset)
			return
		}
		rows, err := h.news.List(r.Context(), entity.NewsListQuery{All: all, Category: q.Get("category"), Limit: limit, Offset: offset})
		if err != nil {
			writeError(w, err)
			return
		}
		payload := make([]newsResponse, len(rows))
		for i, row := range rows {
			payload[i] = response(row)
		}
		httpapi.JSON(w, http.StatusOK, payload)
	}
}

func queryInt(value string, fallback int32) (int32, error) {
	if value == "" {
		return fallback, nil
	}
	v, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
	return int32(v), err
}

func (h handler) ingest(w http.ResponseWriter, r *http.Request) {
	var v entity.NewsIngest
	if !httpapi.Decode(w, r, &v) {
		return
	}
	saved, err := h.news.Ingest(r.Context(), v)
	writeItem(w, http.StatusCreated, saved, err)
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpapi.Error(w, http.StatusBadRequest, "Некорректный идентификатор новости")
	}
	return id, err == nil
}

func (h handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var v entity.NewsEdit
	if !httpapi.Decode(w, r, &v) {
		return
	}
	saved, err := h.news.Update(r.Context(), id, v)
	writeItem(w, http.StatusOK, saved, err)
}

func (h handler) publish(value bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}
		saved, err := h.news.SetPublished(r.Context(), id, value)
		writeItem(w, http.StatusOK, saved, err)
	}
}

func writeItem(w http.ResponseWriter, status int, v entity.News, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, status, response(v))
}

func writeError(w http.ResponseWriter, err error) {
	var invalid entity.NewsValidationError
	if errors.As(err, &invalid) {
		httpapi.Error(w, http.StatusBadRequest, invalid.Error())
		return
	}
	var missing entity.NewsNotFound
	if errors.As(err, &missing) {
		httpapi.Error(w, http.StatusNotFound, missing.Error())
		return
	}
	slog.Error("news storage failed", "error", err)
	httpapi.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}
