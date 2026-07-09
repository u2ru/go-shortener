package main

import (
	"github.com/u2ru/go-shortener/internal/handler"
	"github.com/u2ru/go-shortener/internal/repository"
	"github.com/u2ru/go-shortener/internal/service"
	"log"
	"net/http"
)

func main() {
	repo := repository.NewMemoryURLRepository()
	shortener := service.NewShortener(repo, "localhost:8080")
	h := handler.NewURLHandler(shortener)

	if err := http.ListenAndServe(":8080", h); err != nil {
		log.Fatal(err)
	}
}
