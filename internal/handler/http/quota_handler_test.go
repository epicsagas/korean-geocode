package http

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/epicsagas/korean-geocode/internal/infrastructure/ratelimit"
	"github.com/stretchr/testify/assert"
)

type failingLimiter struct {
	ratelimit.RateLimiter
}

func (f *failingLimiter) GetUsage(ctx context.Context, provider string) (int, error) {
	return 0, errors.New("redis://user:secret@10.0.0.1:6379 connection refused")
}

func TestQuotaHandler_MethodNotAllowed(t *testing.T) {
	limiter := ratelimit.NewMemoryRateLimiter()
	handler := NewQuotaHandler(limiter)

	req := httptest.NewRequest(http.MethodPost, "/v1/quota", nil)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	assert.Contains(t, w.Body.String(), "METHOD_NOT_ALLOWED")
}

func TestQuotaHandler_InvalidProvider(t *testing.T) {
	limiter := ratelimit.NewMemoryRateLimiter()
	handler := NewQuotaHandler(limiter)

	req := httptest.NewRequest(http.MethodGet, "/v1/quota?provider=invalid", nil)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "INVALID_PARAMETER")
}

func TestQuotaHandler_DoesNotLeakBackendError(t *testing.T) {
	handler := NewQuotaHandler(&failingLimiter{})

	req := httptest.NewRequest(http.MethodGet, "/v1/quota?provider=kakao", nil)
	w := httptest.NewRecorder()

	handler.Handle(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.NotContains(t, w.Body.String(), "secret")
	assert.NotContains(t, w.Body.String(), "10.0.0.1")
}
