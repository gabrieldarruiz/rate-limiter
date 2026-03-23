package config

import "testing"

func TestLoadAllowsRedisDBZero(t *testing.T) {
	t.Setenv("REDIS_DB", "0")
	t.Setenv("SERVER_PORT", "8080")
	t.Setenv("RATE_LIMIT_WINDOW", "1s")
	t.Setenv("RATE_LIMIT_IP_REQUESTS_PER_SECOND", "10")
	t.Setenv("RATE_LIMIT_IP_BLOCK_DURATION", "5m")
	t.Setenv("RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND", "10")
	t.Setenv("RATE_LIMIT_TOKEN_BLOCK_DURATION", "5m")
	t.Setenv("RATE_LIMIT_TOKEN_RULES", "")
	t.Setenv("REDIS_ADDR", "redis:6379")
	t.Setenv("REDIS_PASSWORD", "")
	t.Setenv("REDIS_KEY_PREFIX", "rate_limiter")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected config to load, got error: %v", err)
	}

	if cfg.Redis.DB != 0 {
		t.Fatalf("expected redis db 0, got %d", cfg.Redis.DB)
	}
}
