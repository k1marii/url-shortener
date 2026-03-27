package repository

import (
	"database/sql"
	"fmt"

	"url-shortener/internal/model"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) Create(originalURL string, shortCode string) (model.Link, error) {
	query := `
		INSERT INTO links (original_url, short_code)
		VALUES ($1, $2)
		RETURNING id, original_url, short_code, clicks_count, created_at
	`

	var link model.Link

	err := r.db.QueryRow(query, originalURL, shortCode).Scan(
		&link.ID,
		&link.OriginalURL,
		&link.ShortCode,
		&link.ClicksCount,
		&link.CreatedAt,
	)
	if err != nil {
		return model.Link{}, fmt.Errorf("create link: %w", err)
	}

	return link, nil
}

func (r *PostgresRepository) GetByCode(code string) (model.Link, bool, error) {
	query := `
		SELECT id, original_url, short_code, clicks_count, created_at
		FROM links
		WHERE short_code = $1
	`

	var link model.Link

	err := r.db.QueryRow(query, code).Scan(
		&link.ID,
		&link.OriginalURL,
		&link.ShortCode,
		&link.ClicksCount,
		&link.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Link{}, false, nil
		}
		return model.Link{}, false, fmt.Errorf("get by code: %w", err)
	}

	return link, true, nil
}

func (r *PostgresRepository) GetByID(id int64) (model.Link, bool, error) {
	query := `
		SELECT id, original_url, short_code, clicks_count, created_at
		FROM links
		WHERE id = $1
	`

	var link model.Link

	err := r.db.QueryRow(query, id).Scan(
		&link.ID,
		&link.OriginalURL,
		&link.ShortCode,
		&link.ClicksCount,
		&link.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Link{}, false, nil
		}
		return model.Link{}, false, fmt.Errorf("get by id: %w", err)
	}

	return link, true, nil
}

func (r *PostgresRepository) IncrementClicks(code string) (model.Link, bool, error) {
	query := `
		UPDATE links
		SET clicks_count = clicks_count + 1
		WHERE short_code = $1
		RETURNING id, original_url, short_code, clicks_count, created_at
	`

	var link model.Link

	err := r.db.QueryRow(query, code).Scan(
		&link.ID,
		&link.OriginalURL,
		&link.ShortCode,
		&link.ClicksCount,
		&link.CreatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Link{}, false, nil
		}
		return model.Link{}, false, fmt.Errorf("increment clicks: %w", err)
	}

	return link, true, nil
}
