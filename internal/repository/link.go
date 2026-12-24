package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/codinomello/link-go/internal/domain"
	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

var (
	ErrLinkNotFound = errors.New("link not found")
	ErrCodeExists   = errors.New("code already exists")
)

type LinkRepository struct {
	db *sql.DB
}

func NewLinkRepository(db *sql.DB) *LinkRepository {
	return &LinkRepository{db: db}
}

func (r *LinkRepository) Create(ctx context.Context, link *domain.Link) error {
	const query = `
		INSERT INTO links (code, original_url)
		VALUES ($1, $2)
		RETURNING id, created_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		link.Code,
		link.OriginalURL,
	).Scan(&link.ID, &link.CreatedAt)

	var pqErr *pq.Error

	if errors.As(err, &pqErr) &&
		pqErr.Code == "23505" &&
		pqErr.Constraint == "links_code_key" {
		return ErrCodeExists
	}

	if err != nil {
		return fmt.Errorf("create link: %w", err)
	}

	return nil
}

func (r *LinkRepository) FindByCode(
	ctx context.Context,
	code string,
) (*domain.Link, error) {
	const query = `
		SELECT id, code, original_url, created_at
		FROM links
		WHERE code = $1
	`

	var link domain.Link

	err := r.db.QueryRowContext(ctx, query, code).Scan(
		&link.ID,
		&link.Code,
		&link.OriginalURL,
		&link.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrLinkNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("find link by code: %w", err)
	}

	return &link, nil
}
