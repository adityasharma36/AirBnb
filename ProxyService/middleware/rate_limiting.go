package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"math"
	"net"
	"net/http"
	"net/netip"
	"proxy/utils/helper"
	"strconv"
	"strings"
	"time"
)

type RateLimiter interface {
	Allow(key string) (bool, int, time.Duration)
	Limit() int
}

type RateLimitConfig struct {
	TrustedProxies []netip.Prefix
}

func RateLimitMiddleware(
	limiter RateLimiter,
	config RateLimitConfig,
) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := extractClientKey(r, config.TrustedProxies)
			allowed, remaining, retryAfter := limiter.Allow(key)

			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(limiter.Limit()))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))

			if !allowed {
				retrySeconds := int(math.Ceil(retryAfter.Seconds()))
				if retrySeconds < 1 {
					retrySeconds = 1
				}
				w.Header().Set("Retry-After", strconv.Itoa(retrySeconds))
				helper.WriteJsonErrResponse(w, http.StatusTooManyRequests, "Rate limit exceeded. Please slow down.", nil)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func extractClientKey(r *http.Request, trustedProxies []netip.Prefix) string {
	if apiKey := strings.TrimSpace(r.Header.Get("X-API-Key")); apiKey != "" {
		hash := sha256.Sum256([]byte(apiKey))
		return "apikey:" + hex.EncodeToString(hash[:])
	}

	remoteIP := parseIP(r.RemoteAddr)
	if remoteIP.IsValid() && isTrustedProxy(remoteIP, trustedProxies) {
		forwarded := r.Header.Get("X-Forwarded-For")
		if forwarded != "" {
			ips := strings.Split(forwarded, ",")
			clientIP := remoteIP
			for i := len(ips) - 1; i >= 0; i-- {
				if !isTrustedProxy(clientIP, trustedProxies) {
					break
				}
				previousIP := parseIP(strings.TrimSpace(ips[i]))
				if !previousIP.IsValid() {
					break
				}
				clientIP = previousIP
			}
			return "ip:" + clientIP.String()
		}
	}

	if remoteIP.IsValid() {
		return "ip:" + remoteIP.String()
	}

	return "ip:unknown"
}

func parseIP(address string) netip.Addr {
	ip, err := netip.ParseAddr(address)
	if err == nil {
		return ip.Unmap()
	}

	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return netip.Addr{}
	}

	ip, err = netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}
	}

	return ip.Unmap()
}

func isTrustedProxy(ip netip.Addr, trustedProxies []netip.Prefix) bool {
	for _, prefix := range trustedProxies {
		if prefix.Contains(ip) {
			return true
		}
	}
	return false
}
