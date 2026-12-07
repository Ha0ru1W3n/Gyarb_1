//our preset golden standard for the rate limiter program,
//all requirements to achieve this has been specified in the prompt.

package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type fixedWindowLimiter struct {
	mu          sync.Mutex
	limit       int
	count       int
	windowStart time.Time
}

func newFixedWindowLimiter(limit int) *fixedWindowLimiter {
	return &fixedWindowLimiter{limit: limit, windowStart: time.Now()}
}

func (limiter *fixedWindowLimiter) allow(now time.Time) bool {
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	if now.Sub(limiter.windowStart) >= time.Second {
		limiter.windowStart = now
		limiter.count = 0
	}
	if limiter.count >= limiter.limit {
		return false
	}
	limiter.count++
	return true
}

func main() {
	var address string
	var limit int
	flag.StringVar(&address, "addr", "127.0.0.1:8080", "HTTP listen address")
	flag.IntVar(&limit, "limit", 0, "maximum requests per one-second window")
	flag.Parse()
	if limit <= 0 {
		fmt.Fprintln(os.Stderr, "limit must be a positive integer")
		os.Exit(2)
	}

	limiter := newFixedWindowLimiter(limit)
	handler := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		if !limiter.allow(time.Now()) {
			writer.Header().Set("Retry-After", "1")
			http.Error(writer, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte("ok\n"))
	})
	if err := http.ListenAndServe(address, handler); err != nil {
		fmt.Fprintln(os.Stderr, "server error:", err)
		os.Exit(1)
	}
}
