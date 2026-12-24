//go:build integration

package integration

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/codinomello/link-go/internal/cache"
	"github.com/codinomello/link-go/internal/config"
	"github.com/codinomello/link-go/internal/database"
	"github.com/codinomello/link-go/internal/repository"
	"github.com/codinomello/link-go/internal/service"
	"github.com/codinomello/link-go/migrations"
	"github.com/redis/go-redis/v9"
)

func TestLinkLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg := config.Load()
	db, err := database.NewPostgres(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migrations.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(ctx, db); err != nil {
		t.Fatalf("repeat migrations: %v", err)
	}
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	defer redisClient.Close()
	if err := redisClient.Ping(ctx).Err(); err != nil {
		t.Fatal(err)
	}
	svc := service.NewLinkService(repository.NewLinkRepository(db), cache.NewRedis(redisClient), slog.Default())
	link, err := svc.Create(ctx, "https://example.com/integration")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.ExecContext(cleanup, "DELETE FROM links WHERE id = $1 AND code = $2", link.ID, link.Code); err != nil {
			t.Errorf("cleanup database: %v", err)
		}
		if err := redisClient.Del(cleanup, "link:"+link.Code).Err(); err != nil {
			t.Errorf("cleanup cache: %v", err)
		}
	}()
	found, err := svc.Find(ctx, link.Code)
	if err != nil {
		t.Fatal(err)
	}
	if found.ID != link.ID || found.OriginalURL != link.OriginalURL || found.CreatedAt.IsZero() {
		t.Fatalf("unexpected record: %+v", found)
	}
	url, err := svc.Resolve(ctx, link.Code)
	if err != nil || url != link.OriginalURL {
		t.Fatalf("resolve = %q, %v", url, err)
	}
	cached, err := redisClient.Get(ctx, "link:"+link.Code).Result()
	if err != nil || cached != link.OriginalURL {
		t.Fatalf("cached = %q, %v", cached, err)
	}
}
