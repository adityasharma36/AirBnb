
package ratelimit

import (
	"errors"       // Provides errors for invalid configurations.
	"math"         // Provides NaN, Inf, and Ceil calculations.
	"sync"         // Provides mutex and once for concurrency safety.
	"time"         // Provides time tracking and cleanup intervals.
)

// Define errors returned when the limiter configuration is invalid.
var (
	ErrInvalidRate     = errors.New("rate must be greater than zero and finite")
	ErrInvalidCapacity = errors.New("capacity must be greater than zero")
)

// TokenBucket implements the token bucket rate-limiting algorithm.
type TokenBucket struct {
	mu              sync.Mutex        // Protects the shared buckets map and bucket states.
	buckets         map[string]*bucket // Stores a separate bucket for each client.
	rate            float64           // Number of tokens added per second.
	capacity        int               // Maximum number of tokens a bucket can hold.
	cleanupInterval time.Duration     // Interval between inactive bucket cleanup operations.
	stop            chan struct{}     // Signals the cleanup goroutine to stop.
	done            chan struct{}     // Signals that the cleanup goroutine has stopped.
	closeOnce       sync.Once         // Ensures the cleanup goroutine is stopped only once.
}

// bucket stores token information for an individual client.
type bucket struct {
	tokens     float64   // Current number of available tokens.
	lastUpdate time.Time // Last time this bucket was accessed.
}

// NewTokenBucket creates a new token bucket rate limiter.
func NewTokenBucket(rate float64, capacity int) (*TokenBucket, error) {
	// Reject zero, negative, NaN, and infinite refill rates.
	if rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) {
		return nil, ErrInvalidRate
	}

	// Reject zero or negative bucket capacities.
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}

	// Create the rate limiter with its initial configuration.
	tb := &TokenBucket{
		buckets:         make(map[string]*bucket), // Initialize the client bucket map.
		rate:            rate,                     // Store the refill rate.
		capacity:        capacity,                 // Store the maximum bucket capacity.
		cleanupInterval: 10 * time.Minute,         // Remove inactive buckets every 10 minutes.
		stop:            make(chan struct{}),      // Create the cleanup stop channel.
		done:            make(chan struct{}),      // Create the cleanup completion channel.
	}

	// Start the background cleanup goroutine.
	go tb.cleanup()

	// Return the initialized limiter.
	return tb, nil
}

// Allow checks whether a request can consume one token.
// It returns whether the request is allowed, remaining tokens, and retry duration.
func (tb *TokenBucket) Allow(key string) (bool, int, time.Duration) {
	// Lock shared bucket state to prevent concurrent modifications.
	tb.mu.Lock()

	// Ensure the mutex is released when this method returns.
	defer tb.mu.Unlock()

	// Get the current time.
	now := time.Now()

	// Find the bucket belonging to this client.
	b, exists := tb.buckets[key]

	// Create a new bucket if this client has never made a request.
	if !exists {
		// Start with a full bucket and immediately consume one token.
		remaining := tb.capacity - 1

		// Store the newly created bucket.
		tb.buckets[key] = &bucket{
			tokens:     float64(remaining), // Store remaining tokens.
			lastUpdate: now,                // Record the creation time.
		}

		// Allow the first request.
		return true, remaining, 0
	}

	// Calculate the time elapsed since the previous access.
	elapsed := now.Sub(b.lastUpdate).Seconds()

	// Refill tokens according to the configured refill rate.
	b.tokens += elapsed * tb.rate

	// Prevent the bucket from exceeding its maximum capacity.
	if b.tokens > float64(tb.capacity) {
		b.tokens = float64(tb.capacity)
	}

	// Update the last access time, including denied requests.
	b.lastUpdate = now

	// Check whether at least one token is available.
	if b.tokens >= 1 {
		// Consume one token for the current request.
		b.tokens--

		// Return success and the remaining token count.
		return true, int(b.tokens), 0
	}

	// Calculate how long the client must wait for one token.
	waitSeconds := (1 - b.tokens) / tb.rate

	// Convert the waiting time into a Go duration.
	retryAfter := time.Duration(math.Ceil(waitSeconds * float64(time.Second)))

	// Return failure, zero available tokens, and the retry duration.
	return false, 0, retryAfter
}

// Limit returns the maximum burst capacity.
func (tb *TokenBucket) Limit() int {
	// Return the configured bucket capacity.
	return tb.capacity
}

// Close gracefully stops the background cleanup goroutine.
func (tb *TokenBucket) Close() {
	// Ensure the stop signal is sent only once.
	tb.closeOnce.Do(func() {
		// Signal the cleanup goroutine to stop.
		close(tb.stop)

		// Wait until the cleanup goroutine has exited.
		<-tb.done
	})
}

// cleanup periodically removes inactive client buckets.
func (tb *TokenBucket) cleanup() {
	// Create a ticker for periodic cleanup.
	ticker := time.NewTicker(tb.cleanupInterval)

	// Stop the ticker when the goroutine exits.
	defer ticker.Stop()

	// Signal that the cleanup goroutine has finished.
	defer close(tb.done)

	// Listen for cleanup ticks and shutdown signals.
	for {
		select {
		// Run cleanup whenever the ticker fires.
		case <-ticker.C:
			// Lock the bucket map before modifying it.
			tb.mu.Lock()

			// Calculate the inactivity cutoff time.
			cutoff := time.Now().Add(-tb.cleanupInterval)

			// Iterate over all client buckets.
			for key, b := range tb.buckets {
				// Check whether the bucket has been inactive long enough.
				if b.lastUpdate.Before(cutoff) {
					// Remove the inactive client's bucket.
					delete(tb.buckets, key)
				}
			}

			// Release the mutex after cleanup.
			tb.mu.Unlock()

		// Exit when shutdown is requested.
		case <-tb.stop:
			// Return and execute deferred cleanup operations.
			return
		}
	}
}
