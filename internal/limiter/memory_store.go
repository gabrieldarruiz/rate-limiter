package limiter

import (
	"context"
	"sync"
	"time"
)

type MemoryStore struct {
	mu     sync.Mutex
	states map[string]memoryState
}

type memoryState struct {
	WindowStart  time.Time
	Count        int
	BlockedUntil time.Time
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		states: make(map[string]memoryState),
	}
}

func (s *MemoryStore) Evaluate(_ context.Context, rule Rule, now time.Time) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	state := s.states[rule.Key]

	if state.BlockedUntil.After(now) {
		return Result{
			Allowed:    false,
			RetryAfter: state.BlockedUntil.Sub(now),
		}, nil
	}

	windowStart := now.Truncate(rule.Window)
	if !state.WindowStart.Equal(windowStart) {
		state.WindowStart = windowStart
		state.Count = 0
	}

	state.Count++
	if state.Count > rule.Limit {
		state.BlockedUntil = now.Add(rule.BlockDuration)
		s.states[rule.Key] = state
		return Result{
			Allowed:    false,
			RetryAfter: rule.BlockDuration,
		}, nil
	}

	s.states[rule.Key] = state
	return Result{Allowed: true}, nil
}
