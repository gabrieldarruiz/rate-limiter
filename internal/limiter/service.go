package limiter

import (
	"context"
	"fmt"
	"strings"
	"time"
)

type Service struct {
	store    Store
	settings Settings
	now      func() time.Time
}

func NewService(store Store, settings Settings) (*Service, error) {
	return newService(store, settings, time.Now)
}

func NewServiceWithClock(store Store, settings Settings, now func() time.Time) (*Service, error) {
	if now == nil {
		now = time.Now
	}
	return newService(store, settings, now)
}

func newService(store Store, settings Settings, now func() time.Time) (*Service, error) {
	if store == nil {
		return nil, fmt.Errorf("store is required")
	}
	if settings.Window <= 0 {
		return nil, fmt.Errorf("window must be greater than zero")
	}
	if settings.IPLimit <= 0 {
		return nil, fmt.Errorf("ip limit must be greater than zero")
	}
	if settings.IPBlockDuration <= 0 {
		return nil, fmt.Errorf("ip block duration must be greater than zero")
	}
	if settings.TokenLimit <= 0 {
		return nil, fmt.Errorf("token limit must be greater than zero")
	}
	if settings.TokenBlockDuration <= 0 {
		return nil, fmt.Errorf("token block duration must be greater than zero")
	}

	for token, rule := range settings.TokenRules {
		if strings.TrimSpace(token) == "" {
			return nil, fmt.Errorf("token rule token must be present")
		}
		if rule.Limit <= 0 {
			return nil, fmt.Errorf("token rule limit must be greater than zero")
		}
		if rule.BlockDuration <= 0 {
			return nil, fmt.Errorf("token rule block duration must be greater than zero")
		}
	}

	service := &Service{
		store:    store,
		settings: settings,
		now:      now,
	}

	return service, nil
}

func (s *Service) Allow(ctx context.Context, ip, token string) (Result, error) {
	rule := s.ruleFor(ip, token)
	result, err := s.store.Evaluate(ctx, rule, s.now())
	if err != nil {
		return Result{}, err
	}

	return result, nil
}

func (s *Service) ruleFor(ip, token string) Rule {
	token = strings.TrimSpace(token)
	if token != "" {
		tokenRule, ok := s.settings.TokenRules[token]
		if ok {
			return Rule{
				Key:           "token:" + token,
				Limit:         tokenRule.Limit,
				Window:        s.settings.Window,
				BlockDuration: tokenRule.BlockDuration,
			}
		}

		return Rule{
			Key:           "token:" + token,
			Limit:         s.settings.TokenLimit,
			Window:        s.settings.Window,
			BlockDuration: s.settings.TokenBlockDuration,
		}
	}

	ip = strings.TrimSpace(ip)
	if ip == "" {
		ip = "unknown"
	}

	return Rule{
		Key:           "ip:" + ip,
		Limit:         s.settings.IPLimit,
		Window:        s.settings.Window,
		BlockDuration: s.settings.IPBlockDuration,
	}
}
