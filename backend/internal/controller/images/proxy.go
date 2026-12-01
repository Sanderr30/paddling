package images

import (
	"context"
	"errors"
	"net/http"

	"github.com/Sanderr30/paddling/backend/internal/httpapi"
	usecase "github.com/Sanderr30/paddling/backend/internal/usecase/images"
)

type imageService interface {
	Get(context.Context, string) (usecase.Image, error)
}

func Register(mux *http.ServeMux, service imageService) {
	mux.HandleFunc("GET /api/images/proxy", func(w http.ResponseWriter, r *http.Request) {
		image, err := service.Get(r.Context(), r.URL.Query().Get("url"))
		if err != nil {
			writeError(w, err)
			return
		}
		if image.MediaType == "image/svg+xml" {
			w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
		}
		w.Header().Set("Content-Type", image.MediaType)
		w.Header().Set("Cache-Control", "max-age=86400, public")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(image.Data)
	})
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, usecase.ErrInvalidURL):
		httpapi.Error(w, http.StatusBadRequest, "Невалидный URL картинки")
	case errors.Is(err, usecase.ErrUnknownSource):
		httpapi.Error(w, http.StatusBadRequest, "URL картинки не относится к известному источнику")
	case errors.Is(err, usecase.ErrTooLarge):
		httpapi.Error(w, http.StatusBadRequest, "Размер картинки превышает лимит")
	case errors.Is(err, usecase.ErrContentType):
		httpapi.Error(w, http.StatusBadRequest, "URL не является поддерживаемой картинкой")
	case errors.Is(err, usecase.ErrFetch):
		httpapi.Error(w, http.StatusNotFound, "Не удалось получить картинку")
	case errors.Is(err, usecase.ErrUpstreamStatus):
		httpapi.Error(w, http.StatusNotFound, "Источник картинки недоступен")
	default:
		httpapi.Error(w, http.StatusInternalServerError, "Не удалось проверить источник картинки")
	}
}
