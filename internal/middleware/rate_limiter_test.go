package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"rate-limiter/internal/limiter"
	"rate-limiter/internal/middleware"
)

func TestRateLimiterBlocksByIP(t *testing.T) {
	t.Parallel()

	clock := newFakeClock(time.Unix(100, 0))
	service, err := limiter.NewServiceWithClock(
		limiter.NewMemoryStore(),
		limiter.Settings{
			Window:             time.Second,
			IPLimit:            2,
			IPBlockDuration:    2 * time.Second,
			TokenLimit:         10,
			TokenBlockDuration: 2 * time.Second,
		},
		clock.Now,
	)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler := newHandler(service)

	response := performRequest(handler, "10.0.0.1:1234", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected first request to succeed, got %d", response.Code)
	}

	response = performRequest(handler, "10.0.0.1:1234", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected second request to succeed, got %d", response.Code)
	}

	response = performRequest(handler, "10.0.0.1:1234", "")
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("expected third request to be blocked, got %d", response.Code)
	}
	if response.Body.String() != middleware.LimitedMessage {
		t.Fatalf("unexpected response body: %s", response.Body.String())
	}

	response = performRequest(handler, "10.0.0.1:1234", "")
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("expected blocked request to remain blocked, got %d", response.Code)
	}

	clock.Advance(3 * time.Second)

	response = performRequest(handler, "10.0.0.1:1234", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected request after block expiration to succeed, got %d", response.Code)
	}
}

func TestRateLimiterUsesTokenBeforeIP(t *testing.T) {
	t.Parallel()

	clock := newFakeClock(time.Unix(200, 0))
	service, err := limiter.NewServiceWithClock(
		limiter.NewMemoryStore(),
		limiter.Settings{
			Window:             time.Second,
			IPLimit:            1,
			IPBlockDuration:    3 * time.Second,
			TokenLimit:         1,
			TokenBlockDuration: 3 * time.Second,
			TokenRules: map[string]limiter.TokenRule{
				"vip-token": {
					Limit:         3,
					BlockDuration: 3 * time.Second,
				},
			},
		},
		clock.Now,
	)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	handler := newHandler(service)

	response := performRequest(handler, "10.0.0.1:4321", "")
	if response.Code != http.StatusOK {
		t.Fatalf("expected first ip request to succeed, got %d", response.Code)
	}

	response = performRequest(handler, "10.0.0.1:4321", "")
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("expected ip to be blocked on second request, got %d", response.Code)
	}

	for i := 0; i < 3; i++ {
		response = performRequest(handler, "10.0.0.1:4321", "vip-token")
		if response.Code != http.StatusOK {
			t.Fatalf("expected token request %d to succeed, got %d", i+1, response.Code)
		}
	}

	response = performRequest(handler, "10.0.0.1:4321", "vip-token")
	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("expected token request above limit to be blocked, got %d", response.Code)
	}
}

func newHandler(service *limiter.Service) http.Handler {
	rateLimiter := middleware.NewRateLimiter(service)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	return rateLimiter.Handler(mux)
}

func performRequest(handler http.Handler, remoteAddr, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.RemoteAddr = remoteAddr
	if token != "" {
		request.Header.Set("API_KEY", token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(now time.Time) *fakeClock {
	return &fakeClock{now: now}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(duration time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(duration)
}
