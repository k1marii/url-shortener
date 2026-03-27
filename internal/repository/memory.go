package repository

import (
	"sync"
	"time"

	"url-shortener/internal/model"
)

type MemoryStore struct {
	mu          sync.RWMutex
	nextID      int64
	linksByID   map[int64]model.Link
	linksByCode map[string]model.Link
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID:      1,
		linksByID:   make(map[int64]model.Link),
		linksByCode: make(map[string]model.Link),
	}
}

func (s *MemoryStore) Create(originalURL string, shortCode string) model.Link {
	s.mu.Lock()
	defer s.mu.Unlock()

	link := model.Link{
		ID:          s.nextID,
		OriginalURL: originalURL,
		ShortCode:   shortCode,
		ClicksCount: 0,
		CreatedAt:   time.Now(),
	}

	s.linksByID[link.ID] = link
	s.linksByCode[link.ShortCode] = link
	s.nextID++

	return link
}

func (s *MemoryStore) GetByCode(code string) (model.Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.linksByCode[code]
	return link, ok
}

func (s *MemoryStore) IncrementClicks(code string) (model.Link, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	link, ok := s.linksByCode[code]
	if !ok {
		return model.Link{}, false
	}

	link.ClicksCount++

	s.linksByCode[code] = link
	s.linksByID[link.ID] = link

	return link, true
}

func (s *MemoryStore) GetByID(id int64) (model.Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.linksByID[id]
	return link, ok
}

func (s *MemoryStore) GetStatsByID(id int64) (model.Link, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	link, ok := s.linksByID[id]
	return link, ok
}
