package handler

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/u2ru/go-shortener/internal/service"
)

type URLHandler struct {
	shortener *service.Shortener
}

func NewURLHandler(shortener *service.Shortener) *URLHandler {
	return &URLHandler{shortener: shortener}
}

func (h *URLHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodPost && r.URL.Path == "/":
		h.handleCreate(w, r)
	case r.Method == http.MethodGet && isIDPath(r.URL.Path):
		h.handleRedirect(w, r)
	default:
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
	}
}

func (h *URLHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	shortURL, err := h.shortener.Shorten(strings.TrimSpace(string(body)))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write([]byte(shortURL))
}

func (h *URLHandler) handleRedirect(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/")
	if id == "" || strings.ContainsRune(id, '/') {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	originalURL, err := h.shortener.Resolve(id)
	if err != nil {
		if errors.Is(err, service.ErrInvalidID) || errors.Is(err, service.ErrNotFound) {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			return
		}

		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	w.Header().Set("Location", originalURL)
	w.WriteHeader(http.StatusTemporaryRedirect)
}

func isIDPath(path string) bool {
	if len(path) <= 1 || !strings.HasPrefix(path, "/") {
		return false
	}

	return !strings.Contains(path[1:], "/")
}
