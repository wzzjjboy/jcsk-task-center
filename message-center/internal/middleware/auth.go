package middleware

import (
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// AuthMiddleware 认证中间件
func AuthMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 获取Authorization头
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				logx.Infof("missing authorization header from %s", r.RemoteAddr)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Missing authorization header"})
				return
			}

			// 检查Bearer token格式
			if !strings.HasPrefix(authHeader, "Bearer ") {
				logx.Infof("invalid authorization format from %s", r.RemoteAddr)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Invalid authorization format"})
				return
			}

			// 提取token
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token == "" {
				logx.Infof("empty token from %s", r.RemoteAddr)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Empty token"})
				return
			}

			// 验证token（这里使用简单的静态token验证，生产环境应该使用JWT或其他安全方式）
			if !isValidToken(token) {
				logx.Infof("invalid token from %s: %s", r.RemoteAddr, token)
				w.WriteHeader(http.StatusUnauthorized)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Invalid token"})
				return
			}

			// 验证通过，继续处理请求
			logx.Infof("authenticated request from %s", r.RemoteAddr)
			next(w, r)
		}
	}
}

// isValidToken 验证token是否有效
func isValidToken(token string) bool {
	// 这里使用简单的静态token验证
	// 生产环境应该使用JWT验证、数据库查询或其他安全方式
	validTokens := map[string]bool{
		"message-center-api-key-123":     true,
		"message-center-admin-key-456":   true,
		"message-center-monitor-key-789": true,
		// API测试脚本中使用的token
		"test_token_123456":  true,
		"user_token_123456":  true,
		"admin_token_123456": true,
	}

	return validTokens[token]
}

// AuthError 认证错误
type AuthError struct {
	Message string `json:"message"`
}

func (e *AuthError) Error() string {
	return e.Message
}

// StatusCode 返回HTTP状态码
func (e *AuthError) StatusCode() int {
	return http.StatusUnauthorized // 401
}

// OptionalAuthMiddleware 可选认证中间件（用于监控接口等）
func OptionalAuthMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 获取Authorization头
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" {
				// 如果提供了认证头，则验证
				if strings.HasPrefix(authHeader, "Bearer ") {
					token := strings.TrimPrefix(authHeader, "Bearer ")
					if token != "" && isValidToken(token) {
						logx.Infof("authenticated request from %s", r.RemoteAddr)
					} else {
						logx.Infof("invalid token provided from %s", r.RemoteAddr)
					}
				}
			} else {
				logx.Infof("unauthenticated request from %s", r.RemoteAddr)
			}

			// 无论是否认证都继续处理请求
			next(w, r)
		}
	}
}

// APIKeyAuthMiddleware API Key认证中间件
func APIKeyAuthMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 从Header或Query参数获取API Key
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				apiKey = r.URL.Query().Get("api_key")
			}

			if apiKey == "" {
				logx.Infof("missing API key from %s", r.RemoteAddr)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Missing API key"})
				return
			}

			// 验证API Key
			if !isValidAPIKey(apiKey) {
				logx.Infof("invalid API key from %s: %s", r.RemoteAddr, apiKey)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Invalid API key"})
				return
			}

			// 验证通过，继续处理请求
			logx.Infof("API key authenticated request from %s", r.RemoteAddr)
			next(w, r)
		}
	}
}

// isValidAPIKey 验证API Key是否有效
func isValidAPIKey(apiKey string) bool {
	// 这里使用简单的静态API Key验证
	// 生产环境应该使用数据库查询或其他安全方式
	validAPIKeys := map[string]bool{
		"mc-api-key-producer-001": true,
		"mc-api-key-consumer-002": true,
		"mc-api-key-admin-003":    true,
		"mc-api-key-monitor-004":  true,
	}

	return validAPIKeys[apiKey]
}

// AdminAuthMiddleware 管理员认证中间件
func AdminAuthMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 获取Authorization头
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				logx.Infof("missing authorization header for admin access from %s", r.RemoteAddr)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Admin access requires authorization"})
				return
			}

			// 检查Bearer token格式
			if !strings.HasPrefix(authHeader, "Bearer ") {
				logx.Infof("invalid authorization format for admin access from %s", r.RemoteAddr)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Invalid authorization format"})
				return
			}

			// 提取token
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token == "" {
				logx.Infof("empty token for admin access from %s", r.RemoteAddr)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Empty token"})
				return
			}

			// 验证是否为管理员token
			if !isAdminToken(token) {
				logx.Infof("non-admin token for admin access from %s: %s", r.RemoteAddr, token)
				httpx.ErrorCtx(r.Context(), w, &AuthError{Message: "Admin access required"})
				return
			}

			// 验证通过，继续处理请求
			logx.Infof("admin authenticated request from %s", r.RemoteAddr)
			next(w, r)
		}
	}
}

// isAdminToken 验证是否为管理员token
func isAdminToken(token string) bool {
	// 管理员token列表
	adminTokens := map[string]bool{
		"message-center-admin-key-456": true,
		"mc-admin-super-key-999":       true,
	}

	return adminTokens[token]
}

// CORSMiddleware CORS中间件
func CORSMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 设置CORS头
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
			w.Header().Set("Access-Control-Max-Age", "86400")

			// 处理预检请求
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}

			next(w, r)
		}
	}
}

// RequestLoggingMiddleware 请求日志中间件
func RequestLoggingMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			logx.Infof("API request: %s %s from %s, User-Agent: %s",
				r.Method, r.URL.Path, r.RemoteAddr, r.Header.Get("User-Agent"))

			next(w, r)
		}
	}
}
