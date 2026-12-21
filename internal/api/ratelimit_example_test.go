package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func ExampleRateLimitConfig() {
	cfg := RateLimitConfig{RPS: 10, Burst: 20}
	fmt.Println(NewRateLimiter(cfg) != nil)

	// Zero RPS or Burst disables rate limiting: NewRateLimiter returns
	// nil, so callers can mount the middleware unconditionally.
	fmt.Println(NewRateLimiter(RateLimitConfig{}) == nil)

	// Output:
	// true
	// true
}

func ExampleRateLimiter() {
	// A burst of two with a negligible refill rate: the first two
	// requests from a client pass, the third is rejected with 429.
	limiter := NewRateLimiter(RateLimitConfig{RPS: 0.001, Burst: 2})
	handler := limiter.Middleware(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))

	for range 3 {
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/events", nil))
		fmt.Println(rec.Code)
	}

	// Output:
	// 200
	// 200
	// 429
}
