package response

import (
	"encoding/json"
	"net/http"

	"message-center/internal/errors"
	"message-center/internal/logger"
)

// Response 统一响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	TraceID string      `json:"trace_id,omitempty"`
}

// ResponseWriter HTTP响应写入器
type ResponseWriter struct {
	w      http.ResponseWriter
	logger *logger.Logger
}

// NewResponseWriter 创建响应写入器
func NewResponseWriter(w http.ResponseWriter, logger *logger.Logger) *ResponseWriter {
	return &ResponseWriter{
		w:      w,
		logger: logger,
	}
}

// Success 成功响应
func (rw *ResponseWriter) Success(data interface{}) {
	rw.writeResponse(http.StatusOK, 0, "success", data)
}

// Error 错误响应
func (rw *ResponseWriter) Error(err error) {
	if bizErr, ok := errors.IsBusinessError(err); ok {
		rw.writeResponse(bizErr.GetHTTPStatus(), int(bizErr.Code), bizErr.Message, nil)
		if rw.logger != nil {
			rw.logger.LogError(bizErr, "business_error")
		}
	} else {
		rw.writeResponse(http.StatusInternalServerError, 500, "internal server error", nil)
		if rw.logger != nil {
			rw.logger.LogError(err, "internal_error")
		}
	}
}

// BadRequest 400错误响应
func (rw *ResponseWriter) BadRequest(message string) {
	rw.writeResponse(http.StatusBadRequest, 400, message, nil)
}

// Unauthorized 401错误响应
func (rw *ResponseWriter) Unauthorized(message string) {
	rw.writeResponse(http.StatusUnauthorized, 401, message, nil)
}

// Forbidden 403错误响应
func (rw *ResponseWriter) Forbidden(message string) {
	rw.writeResponse(http.StatusForbidden, 403, message, nil)
}

// NotFound 404错误响应
func (rw *ResponseWriter) NotFound(message string) {
	rw.writeResponse(http.StatusNotFound, 404, message, nil)
}

// Conflict 409错误响应
func (rw *ResponseWriter) Conflict(message string) {
	rw.writeResponse(http.StatusConflict, 409, message, nil)
}

// TooManyRequests 429错误响应
func (rw *ResponseWriter) TooManyRequests(message string) {
	rw.writeResponse(http.StatusTooManyRequests, 429, message, nil)
}

// InternalServerError 500错误响应
func (rw *ResponseWriter) InternalServerError(message string) {
	rw.writeResponse(http.StatusInternalServerError, 500, message, nil)
}

// writeResponse 写入响应
func (rw *ResponseWriter) writeResponse(httpStatus, code int, message string, data interface{}) {
	resp := Response{
		Code:    code,
		Message: message,
		Data:    data,
	}

	// 添加TraceID（如果logger中有的话）
	if rw.logger != nil {
		// 这里可以从logger的context中获取TraceID
		// resp.TraceID = rw.logger.GetTraceID()
	}

	rw.w.Header().Set("Content-Type", "application/json")
	rw.w.WriteHeader(httpStatus)

	if err := json.NewEncoder(rw.w).Encode(resp); err != nil {
		if rw.logger != nil {
			rw.logger.LogError(err, "encode_response_error")
		}
	}

	// 记录响应日志
	if rw.logger != nil {
		rw.logger.LogResponse(httpStatus, resp, 0)
	}
}

// 便捷函数

// WriteSuccess 写入成功响应
func WriteSuccess(w http.ResponseWriter, data interface{}) {
	writer := NewResponseWriter(w, nil)
	writer.Success(data)
}

// WriteError 写入错误响应
func WriteError(w http.ResponseWriter, err error) {
	writer := NewResponseWriter(w, nil)
	writer.Error(err)
}

// WriteBadRequest 写入400错误响应
func WriteBadRequest(w http.ResponseWriter, message string) {
	writer := NewResponseWriter(w, nil)
	writer.BadRequest(message)
}

// WriteUnauthorized 写入401错误响应
func WriteUnauthorized(w http.ResponseWriter, message string) {
	writer := NewResponseWriter(w, nil)
	writer.Unauthorized(message)
}

// WriteForbidden 写入403错误响应
func WriteForbidden(w http.ResponseWriter, message string) {
	writer := NewResponseWriter(w, nil)
	writer.Forbidden(message)
}

// WriteNotFound 写入404错误响应
func WriteNotFound(w http.ResponseWriter, message string) {
	writer := NewResponseWriter(w, nil)
	writer.NotFound(message)
}

// WriteConflict 写入409错误响应
func WriteConflict(w http.ResponseWriter, message string) {
	writer := NewResponseWriter(w, nil)
	writer.Conflict(message)
}

// WriteTooManyRequests 写入429错误响应
func WriteTooManyRequests(w http.ResponseWriter, message string) {
	writer := NewResponseWriter(w, nil)
	writer.TooManyRequests(message)
}

// WriteInternalServerError 写入500错误响应
func WriteInternalServerError(w http.ResponseWriter, message string) {
	writer := NewResponseWriter(w, nil)
	writer.InternalServerError(message)
}

// ValidateAndWriteError 验证参数并写入错误响应
func ValidateAndWriteError(w http.ResponseWriter, condition bool, message string) bool {
	if condition {
		WriteBadRequest(w, message)
		return true
	}
	return false
}

// HandlePanic 处理panic并写入错误响应
func HandlePanic(w http.ResponseWriter, logger *logger.Logger) {
	if r := recover(); r != nil {
		if logger != nil {
			logger.LogError(errors.NewBusinessError(errors.ErrCodeInternalError, "panic occurred", r), "panic_recovery")
		}
		WriteInternalServerError(w, "internal server error")
	}
}
