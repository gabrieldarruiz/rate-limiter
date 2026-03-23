package middleware

import (
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"

	"rate-limiter/internal/limiter"
)

const LimitedMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

type RateLimiter struct {
	service *limiter.Service
}

func NewRateLimiter(service *limiter.Service) *RateLimiter {
	return &RateLimiter{service: service}
}

func (m *RateLimiter) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result, err := m.service.Allow(r.Context(), clientIP(r), strings.TrimSpace(r.Header.Get("API_KEY")))
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		if !result.Allowed {
			if result.RetryAfter > 0 {
				w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(result.RetryAfter.Seconds()))))
			}
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(LimitedMessage))
			return
		}

		next.ServeHTTP(w, r)
	})
}

func clientIP(r *http.Request) string {
	forwardedFor := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if forwardedFor != "" {
		parts := strings.Split(forwardedFor, ",")
		if len(parts) > 0 {
			value := strings.TrimSpace(parts[0])
			if value != "" {
				return value
			}
		}
	}

	realIP := strings.TrimSpace(r.Header.Get("X-Real-IP"))
	if realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}

	if strings.TrimSpace(r.RemoteAddr) != "" {
		return strings.TrimSpace(r.RemoteAddr)
	}

	return "unknown"
}
