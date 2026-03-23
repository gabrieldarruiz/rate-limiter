package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"rate-limiter/internal/limiter"

	"github.com/joho/godotenv"
)

type Config struct {
	Server    ServerConfig
	Redis     RedisConfig
	RateLimit RateLimitConfig
}

type ServerConfig struct {
	Port string
}

type RedisConfig struct {
	Addr      string
	Password  string
	DB        int
	KeyPrefix string
}

type RateLimitConfig struct {
	Window             time.Duration
	IPLimit            int
	IPBlockDuration    time.Duration
	TokenLimit         int
	TokenBlockDuration time.Duration
	TokenRules         map[string]limiter.TokenRule
}

func Load() (Config, error) {
	_ = godotenv.Load()

	ipLimit, err := getInt("RATE_LIMIT_IP_REQUESTS_PER_SECOND", 10)
	if err != nil {
		return Config{}, err
	}

	ipBlock, err := getDuration("RATE_LIMIT_IP_BLOCK_DURATION", 5*time.Minute)
	if err != nil {
		return Config{}, err
	}

	tokenLimit, err := getInt("RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND", ipLimit)
	if err != nil {
		return Config{}, err
	}

	tokenBlock, err := getDuration("RATE_LIMIT_TOKEN_BLOCK_DURATION", ipBlock)
	if err != nil {
		return Config{}, err
	}

	window, err := getDuration("RATE_LIMIT_WINDOW", time.Second)
	if err != nil {
		return Config{}, err
	}

	redisDB, err := getNonNegativeInt("REDIS_DB", 0)
	if err != nil {
		return Config{}, err
	}

	tokenRules, err := parseTokenRules(os.Getenv("RATE_LIMIT_TOKEN_RULES"), tokenBlock)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Server: ServerConfig{
			Port: getString("SERVER_PORT", "8080"),
		},
		Redis: RedisConfig{
			Addr:      getString("REDIS_ADDR", "redis:6379"),
			Password:  getString("REDIS_PASSWORD", ""),
			DB:        redisDB,
			KeyPrefix: getString("REDIS_KEY_PREFIX", "rate_limiter"),
		},
		RateLimit: RateLimitConfig{
			Window:             window,
			IPLimit:            ipLimit,
			IPBlockDuration:    ipBlock,
			TokenLimit:         tokenLimit,
			TokenBlockDuration: tokenBlock,
			TokenRules:         tokenRules,
		},
	}, nil
}

func parseTokenRules(raw string, defaultBlock time.Duration) (map[string]limiter.TokenRule, error) {
	rules := make(map[string]limiter.TokenRule)
	if strings.TrimSpace(raw) == "" {
		return rules, nil
	}

	entries := strings.Split(raw, ",")
	for _, entry := range entries {
		parts := strings.Split(strings.TrimSpace(entry), ":")
		if len(parts) < 2 || len(parts) > 3 {
			return nil, fmt.Errorf("invalid RATE_LIMIT_TOKEN_RULES entry: %s", entry)
		}

		token := strings.TrimSpace(parts[0])
		if token == "" {
			return nil, fmt.Errorf("invalid RATE_LIMIT_TOKEN_RULES entry: %s", entry)
		}

		limit, err := strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil || limit <= 0 {
			return nil, fmt.Errorf("invalid token limit for %s", token)
		}

		blockDuration := defaultBlock
		if len(parts) == 3 {
			blockDuration, err = time.ParseDuration(strings.TrimSpace(parts[2]))
			if err != nil || blockDuration <= 0 {
				return nil, fmt.Errorf("invalid token block duration for %s", token)
			}
		}

		rules[token] = limiter.TokenRule{
			Limit:         limit,
			BlockDuration: blockDuration,
		}
	}

	return rules, nil
}

func getString(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return parsed, nil
}

func getNonNegativeInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 0 {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return parsed, nil
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid %s", key)
	}
	return parsed, nil
}
