package handler

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/codinomello/link-go/internal/domain"
	"github.com/codinomello/link-go/internal/repository"
	"github.com/codinomello/link-go/internal/service"
)

type fakeRepository struct {
	link *domain.Link
}

func (r *fakeRepository) Create(ctx context.Context, link *domain.Link) error {
	link.ID = 1
	r.link = link
	return nil
}

func (r *fakeRepository) FindByCode(ctx context.Context, code string) (*domain.Link, error) {
	if r.link == nil || r.link.Code != code {
		return nil, repository.ErrLinkNotFound
	}

	return r.link, nil
}

type fakeCache struct {
	values map[string]string
}

func (c *fakeCache) Get(ctx context.Context, code string) (string, error) {
	return c.values[code], nil
}

func (c *fakeCache) Set(ctx context.Context, code, url string) error {
	c.values[code] = url
	return nil
}

func newTestHandler() *LinkHandler {
	repo := &fakeRepository{}
	cache := &fakeCache{values: make(map[string]string)}

	svc := service.NewLinkService(repo, cache, slog.Default())

	return NewLinkHandler(svc, slog.Default())
}

func TestCreateLink(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(
		http.MethodPost,
		"/links",
		strings.NewReader(`{"url":"https://example.com"}`),
	)

	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
}

func TestCreateLinkInvalidJSON(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(
		http.MethodPost,
		"/links",
		strings.NewReader(`{"url":`),
	)

	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestCreateLinkInvalidURL(t *testing.T) {
	h := newTestHandler()

	req := httptest.NewRequest(
		http.MethodPost,
		"/links",
		strings.NewReader(`{"url":"example.com"}`),
	)

	rec := httptest.NewRecorder()

	h.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestRedirect(t *testing.T) {
	repo := &fakeRepository{
		link: &domain.Link{
			Code:        "abc12345",
			OriginalURL: "https://example.com",
		},
	}

	cache := &fakeCache{values: make(map[string]string)}
	svc := service.NewLinkService(repo, cache, slog.Default())
	h := NewLinkHandler(svc, slog.Default())

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", h.Redirect)

	req := httptest.NewRequest(http.MethodGet, "/abc12345", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Fatalf("status = %d, want 302", rec.Code)
	}

	if got := rec.Header().Get("Location"); got != "https://example.com" {
		t.Errorf("location = %q, want https://example.com", got)
	}
}

func TestRedirectNotFound(t *testing.T) {
	h := newTestHandler()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{code}", h.Redirect)

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestFindLink(t *testing.T) {
	repo := &fakeRepository{link: &domain.Link{
		ID: 1, Code: "abc12345", OriginalURL: "https://example.com",
	}}
	svc := service.NewLinkService(repo, &fakeCache{values: make(map[string]string)}, slog.Default())
	h := NewLinkHandler(svc, slog.Default())
	mux := http.NewServeMux()
	mux.HandleFunc("GET /links/{code}", h.Find)
	for _, tc := range []struct {
		path   string
		status int
	}{
		{"/links/abc12345", http.StatusOK},
		{"/links/missing", http.StatusNotFound},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if tc.status == http.StatusOK && !strings.Contains(rec.Body.String(), `"code":"abc12345"`) {
				t.Fatalf("unexpected response: %s", rec.Body.String())
			}
		})
	}
}
