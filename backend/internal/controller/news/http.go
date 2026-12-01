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

	"github.com/google/uuid"

	"github.com/Sanderr30/paddling/backend/internal/entity"
	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	newsusecase "github.com/Sanderr30/paddling/backend/internal/usecase/news"
	"github.com/Sanderr30/paddling/backend/internal/validation"
)

type newsService interface {
	List(ctx context.Context, query entity.NewsListQuery) ([]entity.News, error)
	Ingest(ctx context.Context, input newsusecase.IngestInput) (entity.News, error)
	Update(ctx context.Context, id uuid.UUID, edit entity.NewsEdit) (entity.News, error)
	SetPublished(ctx context.Context, id uuid.UUID, published bool) (entity.News, error)
}

type handler struct {
	news newsService
}

type editRequest struct {
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Summary  string  `json:"summary"`
	ImageURL *string `json:"imageUrl"`
}

func (req editRequest) edit() entity.NewsEdit {
	return entity.NewsEdit{
		Title:    req.Title,
		Category: req.Category,
		Summary:  req.Summary,
		ImageURL: req.ImageURL,
	}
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

func response(article entity.News) newsResponse {
	return newsResponse{
		ID:          article.ID,
		Title:       article.Title,
		URL:         article.URL,
		Category:    strings.ToLower(article.Category),
		PublishedAt: article.PublishedAt,
		Summary:     article.Summary,
		ImageURL:    article.ImageURL,
		Published:   article.Published,
	}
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
		params := r.URL.Query()
		limit, err := queryInt(params.Get("limit"), 20)
		if err != nil {
			writeError(w, validation.Problems{{Field: "limit", Rule: validation.InvalidLimit}})
			return
		}

		offset, err := queryInt(params.Get("offset"), 0)
		if err != nil {
			writeError(w, validation.Problems{{Field: "offset", Rule: validation.InvalidOffset}})
			return
		}

		articles, err := h.news.List(r.Context(), entity.NewsListQuery{
			All:      all,
			Category: params.Get("category"),
			Limit:    limit,
			Offset:   offset,
		})

		if err != nil {
			writeError(w, err)
			return
		}

		payload := make([]newsResponse, len(articles))
		for i, article := range articles {
			payload[i] = response(article)
		}

		httpapi.JSON(w, http.StatusOK, payload)
	}
}

func queryInt(value string, fallback int32) (int32, error) {
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
	return int32(parsed), err
}

func (h handler) ingest(w http.ResponseWriter, r *http.Request) {
	var req ingestRequest
	if !httpapi.Decode(w, r, &req) {
		return
	}

	saved, err := h.news.Ingest(r.Context(), newsusecase.IngestInput{
		NewsEdit:    req.edit(),
		URL:         req.URL,
		PublishedAt: req.PublishedAt,
		SourceID:    req.SourceID,
	})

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

	var req editRequest
	if !httpapi.Decode(w, r, &req) {
		return
	}

	saved, err := h.news.Update(r.Context(), id, req.edit())
	writeItem(w, http.StatusOK, saved, err)
}

func (h handler) publish(published bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := pathID(w, r)
		if !ok {
			return
		}

		saved, err := h.news.SetPublished(r.Context(), id, published)
		writeItem(w, http.StatusOK, saved, err)
	}
}

func writeItem(w http.ResponseWriter, status int, article entity.News, err error) {
	if err != nil {
		writeError(w, err)
		return
	}

	httpapi.JSON(w, status, response(article))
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
