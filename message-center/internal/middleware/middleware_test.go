package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestAuthMiddleware 测试认证中间件
func TestAuthMiddleware(t *testing.T) {
	middleware := AuthMiddleware()
	
	// 创建测试handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})
	
	handler := middleware(testHandler)

	// 测试缺少Authorization头
	t.Run("Missing Authorization Header", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试无效的Authorization格式
	t.Run("Invalid Authorization Format", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Basic invalid")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试空token
	t.Run("Empty Token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer ")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试无效token
	t.Run("Invalid Token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer invalid-token")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试有效token
	t.Run("Valid Token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("Authorization", "Bearer message-center-api-key-123")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "success", w.Body.String())
	})
}

// TestAPIKeyAuthMiddleware 测试API Key认证中间件
func TestAPIKeyAuthMiddleware(t *testing.T) {
	middleware := APIKeyAuthMiddleware()
	
	// 创建测试handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})
	
	handler := middleware(testHandler)

	// 测试缺少API Key
	t.Run("Missing API Key", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试无效API Key
	t.Run("Invalid API Key", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-API-Key", "invalid-key")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试有效API Key（Header）
	t.Run("Valid API Key in Header", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-API-Key", "mc-api-key-producer-001")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "success", w.Body.String())
	})

	// 测试有效API Key（Query参数）
	t.Run("Valid API Key in Query", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test?api_key=mc-api-key-consumer-002", nil)
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "success", w.Body.String())
	})
}

// TestAdminAuthMiddleware 测试管理员认证中间件
func TestAdminAuthMiddleware(t *testing.T) {
	middleware := AdminAuthMiddleware()
	
	// 创建测试handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("admin success"))
	})
	
	handler := middleware(testHandler)

	// 测试普通用户token
	t.Run("Non-Admin Token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/admin", nil)
		req.Header.Set("Authorization", "Bearer message-center-api-key-123")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	// 测试管理员token
	t.Run("Admin Token", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/admin", nil)
		req.Header.Set("Authorization", "Bearer message-center-admin-key-456")
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "admin success", w.Body.String())
	})
}

// TestTokenBucketLimiter 测试令牌桶限流器
func TestTokenBucketLimiter(t *testing.T) {
	// 创建限流器：每秒2个令牌，容量5
	limiter := NewTokenBucketLimiter(2, 5)

	// 测试初始状态
	t.Run("Initial State", func(t *testing.T) {
		// 应该能够立即获取5个令牌
		for i := 0; i < 5; i++ {
			assert.True(t, limiter.Allow("test-key"))
		}
		
		// 第6个请求应该被拒绝
		assert.False(t, limiter.Allow("test-key"))
	})

	// 测试令牌补充
	t.Run("Token Refill", func(t *testing.T) {
		// 重置限流器
		limiter.Reset("test-key-2")
		
		// 消耗所有令牌
		for i := 0; i < 5; i++ {
			assert.True(t, limiter.Allow("test-key-2"))
		}
		assert.False(t, limiter.Allow("test-key-2"))
		
		// 等待1秒，应该补充2个令牌
		time.Sleep(1100 * time.Millisecond)
		
		// 应该能够获取2个令牌
		assert.True(t, limiter.Allow("test-key-2"))
		assert.True(t, limiter.Allow("test-key-2"))
		assert.False(t, limiter.Allow("test-key-2"))
	})

	// 测试不同key的独立性
	t.Run("Key Independence", func(t *testing.T) {
		// key1消耗所有令牌
		for i := 0; i < 5; i++ {
			assert.True(t, limiter.Allow("key1"))
		}
		assert.False(t, limiter.Allow("key1"))
		
		// key2应该仍然有令牌
		assert.True(t, limiter.Allow("key2"))
	})
}

// TestRateLimitMiddleware 测试限流中间件
func TestRateLimitMiddleware(t *testing.T) {
	// 创建限流器：每秒1个令牌，容量1
	limiter := NewTokenBucketLimiter(1, 1)
	middleware := RateLimitMiddleware(limiter)
	
	// 创建测试handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})
	
	handler := middleware(testHandler)

	// 测试正常请求
	t.Run("Normal Request", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "success", w.Body.String())
	})

	// 测试限流
	t.Run("Rate Limited", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusTooManyRequests, w.Code)
		assert.Equal(t, "0", w.Header().Get("X-RateLimit-Remaining"))
		assert.Equal(t, "60", w.Header().Get("Retry-After"))
	})

	// 测试不同IP的独立性
	t.Run("Different IP Independence", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.2:12345"
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "success", w.Body.String())
	})
}

// TestCORSMiddleware 测试CORS中间件
func TestCORSMiddleware(t *testing.T) {
	middleware := CORSMiddleware()
	
	// 创建测试handler
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("success"))
	})
	
	handler := middleware(testHandler)

	// 测试CORS头设置
	t.Run("CORS Headers", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
		assert.Equal(t, "Content-Type, Authorization, X-API-Key", w.Header().Get("Access-Control-Allow-Headers"))
	})

	// 测试OPTIONS预检请求
	t.Run("OPTIONS Preflight", func(t *testing.T) {
		req := httptest.NewRequest("OPTIONS", "/test", nil)
		w := httptest.NewRecorder()
		
		handler(w, req)
		
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "*", w.Header().Get("Access-Control-Allow-Origin"))
	})
}

// TestGetClientIP 测试获取客户端IP
func TestGetClientIP(t *testing.T) {
	// 测试X-Forwarded-For头
	t.Run("X-Forwarded-For", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Forwarded-For", "192.168.1.1, 10.0.0.1")
		req.RemoteAddr = "127.0.0.1:12345"
		
		ip := getClientIP(req)
		assert.Equal(t, "192.168.1.1, 10.0.0.1", ip)
	})

	// 测试X-Real-IP头
	t.Run("X-Real-IP", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Real-IP", "192.168.1.2")
		req.RemoteAddr = "127.0.0.1:12345"
		
		ip := getClientIP(req)
		assert.Equal(t, "192.168.1.2", ip)
	})

	// 测试RemoteAddr
	t.Run("RemoteAddr", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.3:12345"
		
		ip := getClientIP(req)
		assert.Equal(t, "192.168.1.3:12345", ip)
	})
}
