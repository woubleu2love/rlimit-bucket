package main

import (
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
