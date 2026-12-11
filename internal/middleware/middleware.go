// Package middleware holds cross-cutting HTTP concerns.
package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func deny(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}

// RequestLogger tags each request with an ID and writes a structured log line.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		b := make([]byte, 8)
		_, _ = rand.Read(b)
		id := hex.EncodeToString(b)
		c.Set("request_id", id)
		c.Header("X-Request-ID", id)
		start := time.Now()
		c.Next()
		slog.Info("request", "request_id", id, "method", c.Request.Method, "path", c.Request.URL.Path,
			"status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
	}
}

// Security sets defensive headers and limits the request body size.
func Security(maxBody int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Cache-Control", "no-store")
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
		c.Next()
	}
}

// RateLimit allows perMinute requests per client IP. Zero disables it.
func RateLimit(perMinute int) gin.HandlerFunc {
	var mu sync.Mutex
	counts := map[string]int{}
	window := time.Now()
	return func(c *gin.Context) {
		if perMinute <= 0 {
			return
		}
		mu.Lock()
		if time.Since(window) >= time.Minute {
			counts, window = map[string]int{}, time.Now()
		}
		counts[c.ClientIP()]++
		over := counts[c.ClientIP()] > perMinute
		mu.Unlock()
		if over {
			c.Header("Retry-After", "60")
			deny(c, http.StatusTooManyRequests, "RATE_LIMITED", "too many requests, try again later")
		}
	}
}

// APIKey protects write requests when a key is configured.
func APIKey(key string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if key == "" || c.Request.Method == http.MethodGet {
			return
		}
		if subtle.ConstantTimeCompare([]byte(c.GetHeader("Authorization")), []byte("Bearer "+key)) != 1 {
			deny(c, http.StatusUnauthorized, "UNAUTHORIZED", "a valid Authorization: Bearer token is required")
		}
	}
}
