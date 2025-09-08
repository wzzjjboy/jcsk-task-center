package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"message-center/internal/errors"
	"message-center/internal/logger"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// LoggingMiddleware 增强日志中间件
type LoggingMiddleware struct {
	enhancedLogger *logger.EnhancedLogger
}

// NewLoggingMiddleware 创建日志中间件
func NewLoggingMiddleware() *LoggingMiddleware {
	return &LoggingMiddleware{
		enhancedLogger: logger.APIEnhancedLogger,
	}
}

// Handle HTTP请求日志处理
func (m *LoggingMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		startTime := time.Now()

		// 创建响应写入器包装器
		respWriter := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// 添加请求ID到context
		ctx := r.Context()
		requestID := generateRequestID()
		ctx = context.WithValue(ctx, "request_id", requestID)
		r = r.WithContext(ctx)

		// 记录请求开始
		m.enhancedLogger.Info(ctx, "HTTP request started",
			"method", r.Method,
			"path", r.URL.Path,
			"request_id", requestID,
			"user_agent", r.UserAgent(),
			"remote_addr", r.RemoteAddr,
		)

		// 处理panic
		defer func() {
			if err := recover(); err != nil {
				// 将panic转换为string
				errorMsg := fmt.Sprintf("%v", err)
				m.enhancedLogger.Error(ctx, "HTTP request panic",
					errors.NewBusinessError(errors.ErrCodeInternalError, "panic occurred", errorMsg),
					"method", r.Method,
					"path", r.URL.Path,
					"request_id", requestID,
				)

				httpx.ErrorCtx(ctx, w, errors.NewBusinessError(errors.ErrCodeInternalError, "internal server error"))
			}
		}()

		// 执行下一个处理器
		next(respWriter, r)

		// 记录请求完成
		duration := time.Since(startTime)

		// 记录API调用日志
		m.enhancedLogger.LogAPICall(ctx, r.Method, r.URL.Path, respWriter.statusCode, duration, extractUserID(ctx))

		// 记录性能日志
		if duration > 1*time.Second {
			perfLog := &logger.PerformanceLog{
				Operation: "http_request",
				Duration:  duration,
				Status:    getStatusText(respWriter.statusCode),
				Metadata: map[string]interface{}{
					"method":      r.Method,
					"path":        r.URL.Path,
					"status_code": respWriter.statusCode,
					"user_agent":  r.UserAgent(),
				},
				Threshold: logger.GetPerformanceThreshold("api"),
			}
			m.enhancedLogger.LogPerformance(ctx, perfLog)
		}

		// 记录审计日志（对于状态变更操作）
		if isAuditableOperation(r.Method, r.URL.Path) {
			auditLog := &logger.AuditLog{
				UserID:    extractUserID(ctx),
				Action:    getActionFromRequest(r.Method, r.URL.Path),
				Resource:  getResourceFromPath(r.URL.Path),
				Result:    getResultFromStatus(respWriter.statusCode),
				ClientIP:  r.RemoteAddr,
				UserAgent: r.UserAgent(),
			}
			m.enhancedLogger.LogAudit(ctx, auditLog)
		}

		m.enhancedLogger.Info(ctx, "HTTP request completed",
			"method", r.Method,
			"path", r.URL.Path,
			"status_code", respWriter.statusCode,
			"duration_ms", duration.Milliseconds(),
			"request_id", requestID,
		)
	}
}

// responseWriter 响应写入器包装器
type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

// 辅助函数

func generateRequestID() string {
	return "req_" + time.Now().Format("20060102150405") + "_" + randomString(8)
}

func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}

func extractUserID(ctx context.Context) string {
	if userID := ctx.Value("user_id"); userID != nil {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}
	return "anonymous"
}

func getStatusText(statusCode int) string {
	if statusCode >= 200 && statusCode < 300 {
		return "success"
	} else if statusCode >= 400 && statusCode < 500 {
		return "client_error"
	} else if statusCode >= 500 {
		return "server_error"
	}
	return "unknown"
}

func isAuditableOperation(method, path string) bool {
	// 只审计状态变更操作
	return method == "POST" || method == "PUT" || method == "DELETE"
}

func getActionFromRequest(method, path string) string {
	switch method {
	case "POST":
		return "create"
	case "PUT", "PATCH":
		return "update"
	case "DELETE":
		return "delete"
	case "GET":
		return "read"
	default:
		return "unknown"
	}
}

func getResourceFromPath(path string) string {
	// 从路径中提取资源类型
	if len(path) > 1 && path[0] == '/' {
		parts := strings.Split(path[1:], "/")
		if len(parts) > 0 {
			return parts[0]
		}
	}
	return "unknown"
}

func getResultFromStatus(statusCode int) string {
	if statusCode >= 200 && statusCode < 300 {
		return "success"
	}
	return "failed"
}
