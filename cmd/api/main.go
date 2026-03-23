package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"rate-limiter/internal/config"
	"rate-limiter/internal/limiter"
	"rate-limiter/internal/middleware"

	"github.com/redis/go-redis/v9"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer client.Close()

	if err := client.Ping(context.Background()).Err(); err != nil {
		return err
	}

	service, err := limiter.NewService(
		limiter.NewRedisStore(client, cfg.Redis.KeyPrefix),
		limiter.Settings{
			Window:             cfg.RateLimit.Window,
			IPLimit:            cfg.RateLimit.IPLimit,
			IPBlockDuration:    cfg.RateLimit.IPBlockDuration,
			TokenLimit:         cfg.RateLimit.TokenLimit,
			TokenBlockDuration: cfg.RateLimit.TokenBlockDuration,
			TokenRules:         cfg.RateLimit.TokenRules,
		},
	)
	if err != nil {
		return err
	}

	rateLimiter := middleware.NewRateLimiter(service)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("rate limiter active"))
	})

	server := &http.Server{
		Addr:              ":" + cfg.Server.Port,
		Handler:           rateLimiter.Handler(mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
