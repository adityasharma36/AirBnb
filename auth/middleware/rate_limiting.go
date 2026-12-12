
package middleware

import (
	"crypto/sha256" // Hashes API keys before using them as identifiers.
	"encoding/hex"  // Converts the hash into a string.
	"math"          // Calculates Retry-After seconds.
	"net"           // Parses IP addresses with ports.
	"net/http"      // Provides HTTP handler functionality.
	"net/netip"     // Provides reliable IP address parsing.
	"strconv"       // Converts numbers into strings for headers.
	"strings"       // Handles forwarded IP strings.
	"time"          // Represents retry durations.
)

// RateLimiter defines the methods required by this middleware.
type RateLimiter interface {
	// Allow checks the request and returns its status and remaining tokens.
	Allow(key string) (bool, int, time.Duration)

	// Limit returns the maximum bucket capacity.
	Limit() int
}

// RateLimitConfig contains the middleware configuration.
type RateLimitConfig struct {
	// TrustedProxies contains IP ranges of trusted reverse proxies.
	TrustedProxies []netip.Prefix
}

// RateLimitMiddleware returns a middleware compatible with Chi.
func RateLimitMiddleware(
	limiter RateLimiter,
	config RateLimitConfig,
) func(http.Handler) http.Handler {

	// Return the middleware function expected by Chi.
	return func(next http.Handler) http.Handler {

		// Wrap the next handler with rate-limiting logic.
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// Extract the unique identity of the client.
			key := extractClientKey(r, config.TrustedProxies)

			// Check whether the request is allowed.
			allowed, remaining, retryAfter := limiter.Allow(key)

			// Set the maximum number of tokens allowed.
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limiter.Limit()))

			// Set the number of remaining tokens.
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))

			// Check whether the client has exceeded its limit.
			if !allowed {

				// Convert retry duration into seconds and round upward.
				retrySeconds := int(math.Ceil(retryAfter.Seconds()))

				// Ensure the retry duration is at least one second.
				if retrySeconds < 1 {
					retrySeconds = 1
				}

				// Inform the client when it can retry.
				w.Header().Set("Retry-After", strconv.Itoa(retrySeconds))

				// Return HTTP 429 Too Many Requests.
				http.Error(
					w,
					"Rate limit exceeded. Please slow down.",
					http.StatusTooManyRequests,
				)

				// Stop executing the remaining middleware and handler.
				return
			}

			// Continue to the next middleware or route handler.
			next.ServeHTTP(w, r)
		})
	}
}

// extractClientKey generates a unique identifier for the client.
func extractClientKey(r *http.Request, trustedProxies []netip.Prefix) string {

	// Check whether the request contains an API key.
	if apiKey := strings.TrimSpace(r.Header.Get("X-API-Key")); apiKey != "" {

		// Generate a SHA-256 hash of the API key.
		hash := sha256.Sum256([]byte(apiKey))

		// Return the hashed API key.
		return "apikey:" + hex.EncodeToString(hash[:])
	}

	// Parse the actual remote connection IP.
	remoteIP := parseIP(r.RemoteAddr)

	// Trust forwarded headers only when the direct connection is trusted.
	if remoteIP.IsValid() && isTrustedProxy(remoteIP, trustedProxies) {

		// Read the forwarded IP chain.
		forwarded := r.Header.Get("X-Forwarded-For")

		// Process the chain only when it is present.
		if forwarded != "" {

			// Split the forwarded chain into individual IP addresses.
			ips := strings.Split(forwarded, ",")

			// Start with the actual connecting proxy.
			clientIP := remoteIP

			// Walk through the chain from right to left.
			for i := len(ips) - 1; i >= 0; i-- {

				// Stop if the current address is not a trusted proxy.
				if !isTrustedProxy(clientIP, trustedProxies) {
					break
				}

				// Parse the previous IP address.
				previousIP := parseIP(strings.TrimSpace(ips[i]))

				// Stop if the forwarded address is invalid.
				if !previousIP.IsValid() {
					break
				}

				// Update the current IP address.
				clientIP = previousIP
			}

			// Return the resolved client IP.
			return "ip:" + clientIP.String()
		}
	}

	// Use the actual remote IP when no trusted forwarding is available.
	if remoteIP.IsValid() {
		return "ip:" + remoteIP.String()
	}

	// Return a fallback identifier for invalid remote addresses.
	return "ip:unknown"
}

// parseIP extracts an IP address from an address string.
func parseIP(address string) netip.Addr {

	// Try parsing the address directly.
	ip, err := netip.ParseAddr(address)

	// Return the parsed address when successful.
	if err == nil {
		return ip.Unmap()
	}

	// Extract the host from an address containing a port.
	host, _, err := net.SplitHostPort(address)

	// Return an invalid IP if host extraction fails.
	if err != nil {
		return netip.Addr{}
	}

	// Parse the extracted host.
	ip, err = netip.ParseAddr(host)

	// Return an invalid IP if parsing fails.
	if err != nil {
		return netip.Addr{}
	}

	// Normalize IPv4-mapped IPv6 addresses.
	return ip.Unmap()
}

// isTrustedProxy checks whether an IP belongs to a trusted proxy range.
func isTrustedProxy(ip netip.Addr, trustedProxies []netip.Prefix) bool {

	// Iterate through all trusted proxy ranges.
	for _, prefix := range trustedProxies {

		// Check whether the IP belongs to this range.
		if prefix.Contains(ip) {
			return true
		}
	}

	// Return false when no range matches.
	return false
}
