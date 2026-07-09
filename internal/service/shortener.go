package service

import (
	"crypto/rand"
	"errors"
	"fmt"
	"net/url"
)

const (
	idLength = 8
	maxTries = 10
)

var (
	ErrInvalidURL = errors.New("invalid url")
	ErrInvalidID  = errors.New("invalid id")
	ErrNotFound   = errors.New("not found")
)

type URLRepository interface {
	Save(id, originalURL string) bool
	Get(id string) (string, bool)
}

type Shortener struct {
	store   URLRepository
	baseURL string
}

func NewShortener(store URLRepository, baseURL string) *Shortener {
	return &Shortener{
		store:   store,
		baseURL: baseURL,
	}
}

func (s *Shortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", ErrInvalidURL
	}

	for i := 0; i < maxTries; i++ {
		id, err := generateID(idLength)
		if err != nil {
			return "", err
		}

		if s.store.Save(id, originalURL) {
			return fmt.Sprintf("http://%s/%s", s.baseURL, id), nil
		}
	}

	return "", errors.New("failed to generate unique id")
}

func (s *Shortener) Resolve(id string) (string, error) {
	if id == "" {
		return "", ErrInvalidID
	}

	originalURL, ok := s.store.Get(id)
	if !ok {
		return "", ErrNotFound
	}

	return originalURL, nil
}

func isValidURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}

	return parsed.Scheme != "" && parsed.Host != ""
}

func generateID(length int) (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	buf := make([]byte, length)
	random := make([]byte, length)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}

	for i := range random {
		buf[i] = alphabet[int(random[i])%len(alphabet)]
	}

	return string(buf), nil
}
