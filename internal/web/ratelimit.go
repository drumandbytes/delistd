// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package web

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// RateLimiter allows each key at most `limit` hits per sliding window. Keys
// are an endpoint name per client address (rateKey), so one client can't use
// up another's allowance; idle keys are pruned once there are many.
type RateLimiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	limit  int
	window time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{hits: map[string][]time.Time{}, limit: limit, window: window}
}

// Allow records a hit for key and reports whether it is within the limit. A
// refused hit is not recorded, so a client that keeps trying is let back in
// as soon as its oldest hit leaves the window.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)
	live := rl.hits[key][:0]
	for _, t := range rl.hits[key] {
		if t.After(cutoff) {
			live = append(live, t)
		}
	}
	if len(live) >= rl.limit {
		rl.hits[key] = live
		return false
	}
	rl.hits[key] = append(live, now)
	if len(rl.hits) > maxRateKeys {
		for k, ts := range rl.hits {
			if !ts[len(ts)-1].After(cutoff) {
				delete(rl.hits, k)
			}
		}
	}
	return true
}

// Full reports whether key is at its limit, without recording a hit.
func (rl *RateLimiter) Full(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	n := 0
	cutoff := time.Now().Add(-rl.window)
	for _, t := range rl.hits[key] {
		if t.After(cutoff) {
			n++
		}
	}
	return n >= rl.limit
}

const maxRateKeys = 256

// rateKey is the limiter key for one endpoint and the connecting address
// (RemoteAddr, never a forwarded header a client could set).
func rateKey(r *http.Request, endpoint string) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	return endpoint + "|" + host
}
