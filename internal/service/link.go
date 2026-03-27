package service

import (
	"errors"
	"math/rand"
	"net/url"
	"time"

	"url-shortener/internal/model"
)

var (
	ErrInvalidURL = errors.New("invalid url")
	ErrNotFound   = errors.New("link not found")
)

const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type LinkRepository interface {
	Create(originalURL string, shortCode string) (model.Link, error)
	GetByCode(code string) (model.Link, bool, error)
	GetByID(id int64) (model.Link, bool, error)
	IncrementClicks(code string) (model.Link, bool, error)
}

type LinkService struct {
	repo LinkRepository
}

func NewLinkService(repo LinkRepository) *LinkService {
	return &LinkService{
		repo: repo,
	}
}

func (s *LinkService) CreateShortLink(rawURL string) (model.Link, error) {
	if !isValidURL(rawURL) {
		return model.Link{}, ErrInvalidURL
	}

	for range 5 {
		shortCode := generateShortCode(6)

		link, err := s.repo.Create(rawURL, shortCode)
		if err == nil {
			return link, nil
		}
	}

	return model.Link{}, errors.New("failed to generate unique short code")
}

func (s *LinkService) GetByID(id int64) (model.Link, error) {
	link, ok, err := s.repo.GetByID(id)
	if err != nil {
		return model.Link{}, err
	}
	if !ok {
		return model.Link{}, ErrNotFound
	}
	return link, nil
}

func (s *LinkService) Redirect(code string) (model.Link, error) {
	link, ok, err := s.repo.IncrementClicks(code)
	if err != nil {
		return model.Link{}, err
	}
	if !ok {
		return model.Link{}, ErrNotFound
	}
	return link, nil
}

func isValidURL(raw string) bool {
	parsed, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}

	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

func generateShortCode(length int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	result := make([]byte, length)
	for i := range result {
		result[i] = letters[r.Intn(len(letters))]
	}

	return string(result)
}
