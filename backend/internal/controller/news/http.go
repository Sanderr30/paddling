package news

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	newsusecase "github.com/Sanderr30/paddling/backend/internal/usecase/news"
	"github.com/Sanderr30/paddling/backend/internal/validation"
	"github.com/google/uuid"
)

type newsService interface {
	List(context.Context, entity.NewsListQuery) ([]entity.News, error)
	Ingest(context.Context, newsusecase.IngestInput) (entity.News, error)
	Update(context.Context, uuid.UUID, entity.NewsEdit) (entity.News, error)
	SetPublished(context.Context, uuid.UUID, bool) (entity.News, error)
}

type handler struct{ news newsService }

type editRequest struct {
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Summary  string  `json:"summary"`
	ImageURL *string `json:"imageUrl"`
}

func (in editRequest) edit() entity.NewsEdit {
	return entity.NewsEdit{Title: in.Title, Category: in.Category, Summary: in.Summary, ImageURL: in.ImageURL}
}

type ingestRequest struct {
	editRequest
	URL         string     `json:"url"`
	PublishedAt *time.Time `json:"publishedAt"`
	SourceID    *uuid.UUID `json:"sourceId"`
}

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

func Register(mux *http.ServeMux, service newsService, admin, parser httpapi.Guard) {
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
			writeError(w, validation.Problems{{Field: "limit", Rule: validation.InvalidLimit}})
			return
		}
		offset, err := queryInt(q.Get("offset"), 0)
		if err != nil {
			writeError(w, validation.Problems{{Field: "offset", Rule: validation.InvalidOffset}})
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
	var v ingestRequest
	if !httpapi.Decode(w, r, &v) {
		return
	}
	saved, err := h.news.Ingest(r.Context(), newsusecase.IngestInput{NewsEdit: v.edit(), URL: v.URL, PublishedAt: v.PublishedAt, SourceID: v.SourceID})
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
	var v editRequest
	if !httpapi.Decode(w, r, &v) {
		return
	}
	saved, err := h.news.Update(r.Context(), id, v.edit())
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
	var invalid validation.Problems
	if errors.As(err, &invalid) {
		httpapi.Error(w, http.StatusBadRequest, httpapi.ValidationMessage(invalid))
		return
	}
	var missing entity.NewsNotFound
	if errors.As(err, &missing) {
		message := fmt.Sprintf("Новость %s не найдена", missing.ID)
		if errors.Is(missing, entity.ErrSourceNotFound) {
			message = fmt.Sprintf("Источник %s не найден", missing.ID)
		}
		httpapi.Error(w, http.StatusNotFound, message)
		return
	}
	slog.Error("news storage failed", "error", err)
	httpapi.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}
