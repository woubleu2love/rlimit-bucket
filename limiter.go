package main

import (
	"sync"
	"time"
)

type bucket struct {
	rate     float64
	burst    float64
	tokens   float64
	last     time.Time
	allowed  int64
	rejected int64
}

func newBucket(rate, burst int, now time.Time) *bucket {
	b := &bucket{}
	b.rate = float64(rate)
	b.burst = float64(burst)
	b.tokens = float64(burst)
	b.last = now
	return b
}

func (b *bucket) allow(now time.Time) bool {
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens += elapsed * b.rate
		if b.tokens > b.burst {
			b.tokens = b.burst
		}
		b.last = now
	}
	if b.tokens >= 1 {
		b.tokens--
		b.allowed++
		return true
	}
	b.rejected++
	return false
}

type KeyStats struct {
	Allowed  int64 `json:"allowed"`
	Rejected int64 `json:"rejected"`
}

type Snapshot struct {
	Allowed  int64               `json:"allowed"`
	Rejected int64               `json:"rejected"`
	Keys     map[string]KeyStats `json:"keys"`
}

type Limiter struct {
	mu     sync.Mutex
	rate   int
	burst  int
	now    func() time.Time
	bucket map[string]*bucket
}

func NewLimiter(rate, burst int) *Limiter {
	l := &Limiter{}
	l.rate = rate
	l.burst = burst
	l.now = time.Now
	l.bucket = make(map[string]*bucket)
	return l
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	b, ok := l.bucket[key]
	if !ok {
		b = newBucket(l.rate, l.burst, l.now())
		l.bucket[key] = b
	}
	return b.allow(l.now())
}

func (l *Limiter) Snapshot() Snapshot {
	l.mu.Lock()
	defer l.mu.Unlock()

	out := Snapshot{Keys: make(map[string]KeyStats, len(l.bucket))}
	for key, b := range l.bucket {
		out.Allowed += b.allowed
		out.Rejected += b.rejected
		out.Keys[key] = KeyStats{Allowed: b.allowed, Rejected: b.rejected}
	}
	return out
}
