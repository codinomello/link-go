package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net/url"

	"github.com/codinomello/link-go/internal/domain"
	"github.com/codinomello/link-go/internal/repository"
)

var ErrInvalidURL = errors.New("invalid URL")

type LinkRepository interface {
	Create(ctx context.Context, link *domain.Link) error
	FindByCode(ctx context.Context, code string) (*domain.Link, error)
}

type LinkCache interface {
	Get(ctx context.Context, code string) (string, error)
	Set(ctx context.Context, code, originalURL string) error
}

type LinkService struct {
	repo   LinkRepository
	cache  LinkCache
	logger *slog.Logger
}

func NewLinkService(
	repo LinkRepository,
	cache LinkCache,
	logger *slog.Logger,
) *LinkService {
	return &LinkService{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

func validateURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return ErrInvalidURL
	}

	if (u.Scheme != "http" && u.Scheme != "https") ||
		u.Hostname() == "" {
		return ErrInvalidURL
	}

	return nil
}

func generateCode() (string, error) {
	const alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const length = 8

	code := make([]byte, length)
	max := big.NewInt(int64(len(alphabet)))

	for i := range code {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", fmt.Errorf("generate code: %w", err)
		}

		code[i] = alphabet[n.Int64()]
	}

	return string(code), nil
}

func (s *LinkService) Create(
	ctx context.Context,
	originalURL string,
) (*domain.Link, error) {
	if err := validateURL(originalURL); err != nil {
		return nil, err
	}

	const maxAttempts = 5

	for range maxAttempts {
		code, err := generateCode()
		if err != nil {
			return nil, err
		}

		link := &domain.Link{
			Code:        code,
			OriginalURL: originalURL,
		}

		err = s.repo.Create(ctx, link)
		if errors.Is(err, repository.ErrCodeExists) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("create link: %w", err)
		}

		return link, nil
	}

	return nil, errors.New("could not generate a unique code")
}

func (s *LinkService) Resolve(
	ctx context.Context,
	code string,
) (string, error) {
	originalURL, err := s.cache.Get(ctx, code)

	if err == nil && originalURL != "" {
		return originalURL, nil
	}

	if err != nil {
		s.logger.WarnContext(ctx, "redis get failed", "error", err)
	}

	link, err := s.repo.FindByCode(ctx, code)
	if err != nil {
		return "", err
	}

	if err := s.cache.Set(ctx, code, link.OriginalURL); err != nil {
		s.logger.WarnContext(ctx, "redis set failed", "error", err)
	}

	return link.OriginalURL, nil
}

// Find returns the full link record, including its creation time.
func (s *LinkService) Find(ctx context.Context, code string) (*domain.Link, error) {
	return s.repo.FindByCode(ctx, code)
}
