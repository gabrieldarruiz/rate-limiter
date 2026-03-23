package limiter_test

import (
	"context"
	"testing"
	"time"

	"rate-limiter/internal/limiter"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestRedisStoreBlocksAndRecovers(t *testing.T) {
	t.Parallel()

	mini, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	defer mini.Close()

	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	defer client.Close()

	store := limiter.NewRedisStore(client, "test")
	rule := limiter.Rule{
		Key:           "ip:10.0.0.1",
		Limit:         2,
		Window:        time.Second,
		BlockDuration: 2 * time.Second,
	}

	now := time.Unix(100, 0)
	ctx := context.Background()

	evaluation, err := store.Evaluate(ctx, rule, now)
	if err != nil {
		t.Fatalf("unexpected error on first request: %v", err)
	}
	if !evaluation.Allowed {
		t.Fatalf("expected first request to be allowed")
	}

	evaluation, err = store.Evaluate(ctx, rule, now)
	if err != nil {
		t.Fatalf("unexpected error on second request: %v", err)
	}
	if !evaluation.Allowed {
		t.Fatalf("expected second request to be allowed")
	}

	evaluation, err = store.Evaluate(ctx, rule, now)
	if err != nil {
		t.Fatalf("unexpected error on third request: %v", err)
	}
	if evaluation.Allowed {
		t.Fatalf("expected third request to be blocked")
	}

	evaluation, err = store.Evaluate(ctx, rule, now)
	if err != nil {
		t.Fatalf("unexpected error on blocked request: %v", err)
	}
	if evaluation.Allowed {
		t.Fatalf("expected blocked request to remain blocked")
	}

	mini.FastForward(3 * time.Second)

	evaluation, err = store.Evaluate(ctx, rule, now.Add(3*time.Second))
	if err != nil {
		t.Fatalf("unexpected error after block expiration: %v", err)
	}
	if !evaluation.Allowed {
		t.Fatalf("expected request after block expiration to be allowed")
	}
}
