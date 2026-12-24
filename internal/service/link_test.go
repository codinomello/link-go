package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/codinomello/link-go/internal/domain"
	"github.com/codinomello/link-go/internal/repository"
)

type fakeRepository struct {
	link *domain.Link
}

type failingCache struct{}

type fakeCache struct {
	values map[string]string
}

func (r *fakeRepository) Create(
	ctx context.Context,
	link *domain.Link,
) error {
	link.ID = 1
	r.link = link
	return nil
}

func (r *fakeRepository) FindByCode(
	ctx context.Context,
	code string,
) (*domain.Link, error) {
	if r.link == nil || r.link.Code != code {
		return nil, repository.ErrLinkNotFound
	}

	return r.link, nil
}

func (c *fakeCache) Get(
	ctx context.Context,
	code string,
) (string, error) {
	return c.values[code], nil
}

func (c *fakeCache) Set(
	ctx context.Context,
	code, originalURL string,
) error {
	c.values[code] = originalURL
	return nil
}

func TestCreateLink(t *testing.T) {
	repo := &fakeRepository{}
	cache := &fakeCache{values: make(map[string]string)}
	svc := NewLinkService(repo, cache, slog.Default())

	link, err := svc.Create(
		context.Background(),
		"https://example.com",
	)
	if err != nil {
		t.Fatal(err)
	}

	if link.OriginalURL != "https://example.com" {
		t.Errorf("unexpected URL: %s", link.OriginalURL)
	}

	if len(link.Code) != 8 {
		t.Errorf("code length = %d, want 8", len(link.Code))
	}

	if repo.link == nil {
		t.Fatal("link was not saved")
	}
}

func TestResolveCacheMiss(t *testing.T) {
	repo := &fakeRepository{
		link: &domain.Link{
			Code:        "abc12345",
			OriginalURL: "https://example.com",
		},
	}

	cache := &fakeCache{values: make(map[string]string)}
	svc := NewLinkService(repo, cache, slog.Default())

	url, err := svc.Resolve(context.Background(), "abc12345")
	if err != nil {
		t.Fatal(err)
	}

	if url != "https://example.com" {
		t.Errorf("unexpected URL: %s", url)
	}

	if cache.values["abc12345"] != url {
		t.Error("link was not cached")
	}
}

func TestResolveCacheHit(t *testing.T) {
	repo := &fakeRepository{}

	cache := &fakeCache{
		values: map[string]string{
			"abc12345": "https://example.com",
		},
	}

	svc := NewLinkService(repo, cache, slog.Default())

	url, err := svc.Resolve(context.Background(), "abc12345")
	if err != nil {
		t.Fatal(err)
	}

	if url != "https://example.com" {
		t.Errorf("unexpected URL: %s", url)
	}
}

func (c *failingCache) Get(ctx context.Context, code string) (string, error) {
	return "", errors.New("redis unavailable")
}

func (c *failingCache) Set(ctx context.Context, code, url string) error {
	return errors.New("redis unavailable")
}

func TestResolveRedisUnavailable(t *testing.T) {
	repo := &fakeRepository{
		link: &domain.Link{
			Code:        "abc12345",
			OriginalURL: "https://example.com",
		},
	}

	svc := NewLinkService(repo, &failingCache{}, slog.Default())

	url, err := svc.Resolve(context.Background(), "abc12345")
	if err != nil {
		t.Fatal(err)
	}

	if url != "https://example.com" {
		t.Errorf("unexpected URL: %s", url)
	}
}
