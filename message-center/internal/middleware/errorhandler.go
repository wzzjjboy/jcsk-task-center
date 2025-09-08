package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"message-center/internal/errors"

	"github.com/zeromicro/go-zero/core/logx"
)

// ErrorResponse 统一错误响应格式
type ErrorResponse struct {
	Code      string      `json:"code"`
	Message   string      `json:"message"`
	Details   interface{} `json:"details,omitempty"`
	Timestamp string      `json:"timestamp"`
	RequestID string      `json:"request_id,omitempty"`
}

// ValidationError 验证错误
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Value   string `json:"value,omitempty"`
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation failed for field '%s': %s", e.Field, e.Message)
}

// ErrorHandlerMiddleware 错误处理中间件
func ErrorHandlerMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					// 记录panic信息
					logx.Errorf("panic recovered: %v\nstack trace:\n%s", err, debug.Stack())

					// 返回内部服务器错误
					errorResp := &ErrorResponse{
						Code:      "INTERNAL_SERVER_ERROR",
						Message:   "Internal server error",
						Timestamp: time.Now().Format(time.RFC3339),
						RequestID: getRequestID(r),
					}

					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusInternalServerError)
					json.NewEncoder(w).Encode(errorResp)
				}
			}()

			next(w, r)
		}
	}
}

// CustomErrorHandler 自定义错误处理器
func CustomErrorHandler(err error) (int, interface{}) {
	logx.Errorf("API error: %v", err)

	// 根据错误类型返回不同的响应
	switch e := err.(type) {
	case *errors.BusinessError:
		return handleBusinessError(e)
	case *ValidationError:
		return handleValidationError(e)
	case *AuthError:
		return handleAuthError(e)
	default:
		return handleGenericError(err)
	}
}

// handleBusinessError 处理业务错误
func handleBusinessError(err *errors.BusinessError) (int, interface{}) {
	statusCode := err.GetHTTPStatus()

	errorResp := &ErrorResponse{
		Code:      fmt.Sprintf("%d", err.Code),
		Message:   err.Message,
		Details:   err.Details,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	return statusCode, errorResp
}

// handleValidationError 处理验证错误
func handleValidationError(err *ValidationError) (int, interface{}) {
	errorResp := &ErrorResponse{
		Code:      "VALIDATION_ERROR",
		Message:   "Request validation failed",
		Details:   err,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	return http.StatusBadRequest, errorResp
}

// handleAuthError 处理认证错误
func handleAuthError(err *AuthError) (int, interface{}) {
	errorResp := &ErrorResponse{
		Code:      "AUTHENTICATION_ERROR",
		Message:   err.Message,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	return http.StatusUnauthorized, errorResp
}

// handleRateLimitError 处理限流错误
func handleRateLimitError(err error) (int, interface{}) {
	errorResp := &ErrorResponse{
		Code:      "RATE_LIMIT_EXCEEDED",
		Message:   err.Error(),
		Timestamp: time.Now().Format(time.RFC3339),
	}

	return http.StatusTooManyRequests, errorResp
}

// handleGenericError 处理通用错误
func handleGenericError(err error) (int, interface{}) {
	// 首先检查是否为业务错误
	if bizErr, ok := errors.IsBusinessError(err); ok {
		return handleBusinessError(bizErr)
	}

	message := err.Error()
	code := "UNKNOWN_ERROR"
	statusCode := http.StatusInternalServerError

	// 根据错误消息判断错误类型
	switch {
	case strings.Contains(message, "not found"):
		code = "NOT_FOUND"
		statusCode = http.StatusNotFound
	case strings.Contains(message, "invalid"):
		code = "INVALID_REQUEST"
		statusCode = http.StatusBadRequest
	case strings.Contains(message, "timeout"):
		code = "TIMEOUT"
		statusCode = http.StatusRequestTimeout
	case strings.Contains(message, "connection"):
		code = "CONNECTION_ERROR"
		statusCode = http.StatusServiceUnavailable
	case strings.Contains(message, "unauthorized"):
		code = "UNAUTHORIZED"
		statusCode = http.StatusUnauthorized
	case strings.Contains(message, "forbidden"):
		code = "FORBIDDEN"
		statusCode = http.StatusForbidden
	}

	errorResp := &ErrorResponse{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	return statusCode, errorResp
}

// getStatusCodeFromErrorCode 根据错误代码获取HTTP状态码
func getStatusCodeFromErrorCode(code string) int {
	statusMap := map[string]int{
		"INVALID_REQUEST":       http.StatusBadRequest,
		"VALIDATION_ERROR":      http.StatusBadRequest,
		"AUTHENTICATION_ERROR":  http.StatusUnauthorized,
		"AUTHORIZATION_ERROR":   http.StatusForbidden,
		"NOT_FOUND":             http.StatusNotFound,
		"CONFLICT":              http.StatusConflict,
		"RATE_LIMIT_EXCEEDED":   http.StatusTooManyRequests,
		"INTERNAL_SERVER_ERROR": http.StatusInternalServerError,
		"SERVICE_UNAVAILABLE":   http.StatusServiceUnavailable,
		"TIMEOUT":               http.StatusRequestTimeout,
	}

	if status, exists := statusMap[code]; exists {
		return status
	}

	return http.StatusInternalServerError
}

// getRequestID 获取请求ID
func getRequestID(r *http.Request) string {
	// 尝试从Header获取请求ID
	if requestID := r.Header.Get("X-Request-ID"); requestID != "" {
		return requestID
	}

	// 如果没有，生成一个简单的请求ID
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

// RequestIDMiddleware 请求ID中间件
func RequestIDMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 获取或生成请求ID
			requestID := r.Header.Get("X-Request-ID")
			if requestID == "" {
				requestID = fmt.Sprintf("req_%d", time.Now().UnixNano())
			}

			// 设置响应头
			w.Header().Set("X-Request-ID", requestID)

			// 将请求ID添加到context中（如果需要的话）
			// ctx := context.WithValue(r.Context(), "request_id", requestID)
			// r = r.WithContext(ctx)

			next(w, r)
		}
	}
}

// ResponseTimeMiddleware 响应时间中间件
func ResponseTimeMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			next(w, r)

			duration := time.Since(start)
			w.Header().Set("X-Response-Time", duration.String())

			logx.Infof("API %s %s completed in %v", r.Method, r.URL.Path, duration)
		}
	}
}

// SecurityHeadersMiddleware 安全头中间件
func SecurityHeadersMiddleware() func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			// 设置安全相关的HTTP头
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("X-XSS-Protection", "1; mode=block")
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			w.Header().Set("Content-Security-Policy", "default-src 'self'")
			w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

			next(w, r)
		}
	}
}

// NewValidationError 创建验证错误
func NewValidationError(field, message, value string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
		Value:   value,
	}
}
