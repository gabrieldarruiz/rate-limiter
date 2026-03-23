package limiter

import (
	"context"
	"time"
)

type TokenRule struct {
	Limit         int
	BlockDuration time.Duration
}

type Settings struct {
	Window             time.Duration
	IPLimit            int
	IPBlockDuration    time.Duration
	TokenLimit         int
	TokenBlockDuration time.Duration
	TokenRules         map[string]TokenRule
}

type Rule struct {
	Key           string
	Limit         int
	Window        time.Duration
	BlockDuration time.Duration
}

type Result struct {
	Allowed    bool
	RetryAfter time.Duration
}

type Store interface {
	Evaluate(ctx context.Context, rule Rule, now time.Time) (Result, error)
}
