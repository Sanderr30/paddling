package news

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type handler struct{ news service }

func Register(mux *http.ServeMux, db *pgxpool.Pool, admin, parser httpapi.Guard) {
	handler{news: service{store: postgres{db}}}.routes(mux, admin, parser)
}

func (h handler) routes(mux *http.ServeMux, admin, parser httpapi.Guard) {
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
			writeError(w, invalidLimit)
			return
		}
		offset, err := queryInt(q.Get("offset"), 0)
		if err != nil {
			writeError(w, invalidOffset)
			return
		}
		rows, err := h.news.List(r.Context(), listQuery{All: all, Category: q.Get("category"), Limit: limit, Offset: offset})
		if err != nil {
			writeError(w, err)
			return
		}
		httpapi.JSON(w, http.StatusOK, rows)
	}
}

func queryInt(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	v, err := strconv.ParseInt(strings.TrimSpace(value), 10, 32)
	return int(v), err
}

func (h handler) ingest(w http.ResponseWriter, r *http.Request) {
	var v incoming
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
	var v editable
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

func writeItem(w http.ResponseWriter, status int, v item, err error) {
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, status, v)
}

func writeError(w http.ResponseWriter, err error) {
	var invalid validationError
	if errors.As(err, &invalid) {
		httpapi.Error(w, http.StatusBadRequest, invalid.Error())
		return
	}
	var missing notFound
	if errors.As(err, &missing) {
		httpapi.Error(w, http.StatusNotFound, missing.Error())
		return
	}
	slog.Error("news storage failed", "error", err)
	httpapi.Error(w, http.StatusInternalServerError, "Внутренняя ошибка сервера")
}
