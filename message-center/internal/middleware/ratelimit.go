package middleware

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// RateLimiter 限流器接口
type RateLimiter interface {
	Allow(key string) bool
	Reset(key string)
}

// TokenBucketLimiter 令牌桶限流器
type TokenBucketLimiter struct {
	mu              sync.RWMutex
	buckets         map[string]*TokenBucket
	rate            int           // 每秒生成的令牌数
	capacity        int           // 桶容量
	cleanupInterval time.Duration // 清理间隔
}

// TokenBucket 令牌桶
type TokenBucket struct {
	tokens     int       // 当前令牌数
	capacity   int       // 桶容量
	rate       int       // 每秒生成的令牌数
	lastRefill time.Time // 上次填充时间
}

// NewTokenBucketLimiter 创建令牌桶限流器
func NewTokenBucketLimiter(rate, capacity int) *TokenBucketLimiter {
	limiter := &TokenBucketLimiter{
		buckets:         make(map[string]*TokenBucket),
		rate:            rate,
		capacity:        capacity,
		cleanupInterval: 5 * time.Minute,
	}

	// 启动清理goroutine
	go limiter.cleanup()

	return limiter
}

// Allow 检查是否允许请求
func (l *TokenBucketLimiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	bucket, exists := l.buckets[key]
	if !exists {
		bucket = &TokenBucket{
			tokens:     l.capacity,
			capacity:   l.capacity,
			rate:       l.rate,
			lastRefill: time.Now(),
		}
		l.buckets[key] = bucket
	}

	// 填充令牌
	now := time.Now()
	elapsed := now.Sub(bucket.lastRefill)
	tokensToAdd := int(elapsed.Seconds()) * bucket.rate
	if tokensToAdd > 0 {
		bucket.tokens += tokensToAdd
		if bucket.tokens > bucket.capacity {
			bucket.tokens = bucket.capacity
		}
		bucket.lastRefill = now
	}

	// 检查是否有可用令牌
	if bucket.tokens > 0 {
		bucket.tokens--
		return true
	}

	return false
}

// Reset 重置限流器
func (l *TokenBucketLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.buckets, key)
}

// cleanup 清理过期的桶
func (l *TokenBucketLimiter) cleanup() {
	ticker := time.NewTicker(l.cleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		l.mu.Lock()
		now := time.Now()
		for key, bucket := range l.buckets {
			// 如果桶超过清理间隔时间没有使用，则删除
			if now.Sub(bucket.lastRefill) > l.cleanupInterval {
				delete(l.buckets, key)
			}
		}
		l.mu.Unlock()
	}
}

// RateLimitError 限流错误
type RateLimitError struct {
	Message string `json:"message"`
	Code    string `json:"code"`
}

func (e *RateLimitError) Error() string {
	return e.Message
}

// RateLimitMiddleware 限流中间件
func RateLimitMiddleware(limiter RateLimiter) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 使用IP地址作为限流key
			key := getClientIP(r)

			if !limiter.Allow(key) {
				logx.Infof("rate limit exceeded for %s %s from %s", r.Method, r.URL.Path, key)

				// 设置限流响应头
				w.Header().Set("X-RateLimit-Limit", "100")
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", "60")

				httpx.ErrorCtx(r.Context(), w, &RateLimitError{
					Message: "Rate limit exceeded",
					Code:    "RATE_LIMIT_EXCEEDED",
				})
				return
			}

			next(w, r)
		}
	}
}

// APIRateLimitMiddleware API限流中间件（基于API Key）
func APIRateLimitMiddleware(limiter RateLimiter) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 使用API Key作为限流key，如果没有则使用IP
			key := r.Header.Get("X-API-Key")
			if key == "" {
				key = r.URL.Query().Get("api_key")
			}
			if key == "" {
				key = getClientIP(r)
			}

			if !limiter.Allow(key) {
				logx.Infof("API rate limit exceeded for %s %s from %s (key: %s)",
					r.Method, r.URL.Path, getClientIP(r), key)

				// 设置限流响应头
				w.Header().Set("X-RateLimit-Limit", "1000")
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", "60")

				httpx.ErrorCtx(r.Context(), w, &RateLimitError{
					Message: "API rate limit exceeded",
					Code:    "API_RATE_LIMIT_EXCEEDED",
				})
				return
			}

			next(w, r)
		}
	}
}

// ProducerRateLimitMiddleware 生产者限流中间件（更严格的限制）
func ProducerRateLimitMiddleware(limiter RateLimiter) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 使用API Key + IP作为限流key
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				apiKey = r.URL.Query().Get("api_key")
			}

			key := fmt.Sprintf("producer:%s:%s", apiKey, getClientIP(r))

			if !limiter.Allow(key) {
				logx.Infof("producer rate limit exceeded for %s %s from %s (key: %s)",
					r.Method, r.URL.Path, getClientIP(r), apiKey)

				// 设置限流响应头
				w.Header().Set("X-RateLimit-Limit", "500")
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", "60")

				httpx.ErrorCtx(r.Context(), w, &RateLimitError{
					Message: "Producer rate limit exceeded",
					Code:    "PRODUCER_RATE_LIMIT_EXCEEDED",
				})
				return
			}

			next(w, r)
		}
	}
}

// getClientIP 获取客户端IP地址
func getClientIP(r *http.Request) string {
	// 检查X-Forwarded-For头
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		// 取第一个IP
		if idx := len(xff); idx > 0 {
			if commaIdx := 0; commaIdx < idx {
				for i, c := range xff {
					if c == ',' {
						commaIdx = i
						break
					}
				}
				if commaIdx > 0 {
					return xff[:commaIdx]
				}
			}
			return xff
		}
	}

	// 检查X-Real-IP头
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// 使用RemoteAddr
	return r.RemoteAddr
}

// BurstRateLimitMiddleware 突发限流中间件
func BurstRateLimitMiddleware(normalRate, burstRate, burstDuration int) func(http.HandlerFunc) http.HandlerFunc {
	normalLimiter := NewTokenBucketLimiter(normalRate, normalRate*2)
	burstLimiter := NewTokenBucketLimiter(burstRate, burstRate)

	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			key := getClientIP(r)

			// 首先检查突发限流
			if !burstLimiter.Allow(fmt.Sprintf("burst:%s", key)) {
				logx.Infof("burst rate limit exceeded for %s %s from %s", r.Method, r.URL.Path, key)

				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", burstRate))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", "10")

				httpx.ErrorCtx(r.Context(), w, &RateLimitError{
					Message: "Burst rate limit exceeded",
					Code:    "BURST_RATE_LIMIT_EXCEEDED",
				})
				return
			}

			// 然后检查正常限流
			if !normalLimiter.Allow(fmt.Sprintf("normal:%s", key)) {
				logx.Infof("normal rate limit exceeded for %s %s from %s", r.Method, r.URL.Path, key)

				w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", normalRate))
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.Header().Set("Retry-After", "60")

				httpx.ErrorCtx(r.Context(), w, &RateLimitError{
					Message: "Rate limit exceeded",
					Code:    "RATE_LIMIT_EXCEEDED",
				})
				return
			}

			next(w, r)
		}
	}
}
