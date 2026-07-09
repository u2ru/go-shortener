package repository

import "sync"

type MemoryURLRepository struct {
	mu   sync.RWMutex
	data map[string]string
}

func NewMemoryURLRepository() *MemoryURLRepository {
	return &MemoryURLRepository{
		data: make(map[string]string),
	}
}

func (r *MemoryURLRepository) Save(id, originalURL string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.data[id]; exists {
		return false
	}

	r.data[id] = originalURL
	return true
}

func (r *MemoryURLRepository) Get(id string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	originalURL, ok := r.data[id]
	return originalURL, ok
}
