package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

type Guard func(http.HandlerFunc) http.HandlerFunc

func JSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"message": message, "time": time.Now().Format("2006-01-02T15:04:05.999999999")})
}

func Decode(w http.ResponseWriter, r *http.Request, dest any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	if err := dec.Decode(dest); err != nil {
		Error(w, http.StatusBadRequest, "Некорректное тело запроса")
		return false
	}
	if err := dec.Decode(new(any)); !errors.Is(err, io.EOF) {
		Error(w, http.StatusBadRequest, "Некорректное тело запроса")
		return false
	}
	return true
}
