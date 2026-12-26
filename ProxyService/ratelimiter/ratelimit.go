package ratelimit

import (
	"errors"
	"math"
	"sync"
	"time"
)

var (
	ErrInvalidRate     = errors.New("rate must be greater than zero and finite")
	ErrInvalidCapacity = errors.New("capacity must be greater than zero")
)

type TokenBucket struct {
	mu              sync.Mutex
	buckets         map[string]*bucket
	rate            float64
	capacity        int
	cleanupInterval time.Duration
	stop            chan struct{}
	done            chan struct{}
	closeOnce       sync.Once
}

type bucket struct {
	tokens     float64
	lastUpdate time.Time
}

func NewTokenBucket(rate float64, capacity int) (*TokenBucket, error) {
	if rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
		return nil, ErrInvalidRate
	}
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}

	tb := &TokenBucket{
		buckets:         make(map[string]*bucket),
		rate:            rate,
		capacity:        capacity,
		cleanupInterval: 10 * time.Minute,
		stop:            make(chan struct{}),
		done:            make(chan struct{}),
	}

	go tb.cleanup()
	return tb, nil
}

func (tb *TokenBucket) Allow(key string) (bool, int, time.Duration) {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	b, exists := tb.buckets[key]
	if !exists {
		remaining := tb.capacity - 1
		tb.buckets[key] = &bucket{
			tokens:     float64(remaining),
			lastUpdate: now,
		}
		return true, remaining, 0
	}

	elapsed := now.Sub(b.lastUpdate).Seconds()
	b.tokens += elapsed * tb.rate
	if b.tokens > float64(tb.capacity) {
		b.tokens = float64(tb.capacity)
	}
	b.lastUpdate = now

	if b.tokens >= 1 {
		b.tokens--
		return true, int(b.tokens), 0
	}

	waitSeconds := (1 - b.tokens) / tb.rate
	retryAfter := time.Duration(math.Ceil(waitSeconds * float64(time.Second)))
	return false, 0, retryAfter
}

func (tb *TokenBucket) Limit() int {
	return tb.capacity
}

func (tb *TokenBucket) Close() {
	tb.closeOnce.Do(func() {
		close(tb.stop)
		<-tb.done
	})
}

func (tb *TokenBucket) cleanup() {
	ticker := time.NewTicker(tb.cleanupInterval)
	defer ticker.Stop()
	defer close(tb.done)

	for {
		select {
		case <-ticker.C:
			tb.mu.Lock()
			cutoff := time.Now().Add(-tb.cleanupInterval)
			for key, b := range tb.buckets {
				if b.lastUpdate.Before(cutoff) {
					delete(tb.buckets, key)
				}
			}
			tb.mu.Unlock()
		case <-tb.stop:
			return
		}
	}
}
