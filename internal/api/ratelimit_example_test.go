package api

import "fmt"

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
