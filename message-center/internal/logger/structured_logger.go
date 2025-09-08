package logger

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// StructuredLogger 结构化日志记录器
type StructuredLogger struct {
	component string
}

// NewStructuredLogger 创建结构化日志记录器
func NewStructuredLogger(component string) *StructuredLogger {
	return &StructuredLogger{
		component: component,
	}
}

// LogLevel 日志级别
type LogLevel string

const (
	LogLevelDebug LogLevel = "DEBUG"
	LogLevelInfo  LogLevel = "INFO"
	LogLevelWarn  LogLevel = "WARN"
	LogLevelError LogLevel = "ERROR"
	LogLevelFatal LogLevel = "FATAL"
)

// LogEntry 日志条目
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     LogLevel               `json:"level"`
	Component string                 `json:"component"`
	Message   string                 `json:"message"`
	TraceID   string                 `json:"trace_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	Action    string                 `json:"action,omitempty"`
	Resource  string                 `json:"resource,omitempty"`
	Duration  string                 `json:"duration,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// Debug 记录调试日志
func (l *StructuredLogger) Debug(ctx context.Context, message string, data ...map[string]interface{}) {
	l.log(ctx, LogLevelDebug, message, "", data...)
}

// Info 记录信息日志
func (l *StructuredLogger) Info(ctx context.Context, message string, data ...map[string]interface{}) {
	l.log(ctx, LogLevelInfo, message, "", data...)
}

// Warn 记录警告日志
func (l *StructuredLogger) Warn(ctx context.Context, message string, data ...map[string]interface{}) {
	l.log(ctx, LogLevelWarn, message, "", data...)
}

// Error 记录错误日志
func (l *StructuredLogger) Error(ctx context.Context, message string, err error, data ...map[string]interface{}) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	l.log(ctx, LogLevelError, message, errorMsg, data...)
}

// Fatal 记录致命错误日志
func (l *StructuredLogger) Fatal(ctx context.Context, message string, err error, data ...map[string]interface{}) {
	errorMsg := ""
	if err != nil {
		errorMsg = err.Error()
	}
	l.log(ctx, LogLevelFatal, message, errorMsg, data...)
}

// LogOperation 记录操作日志
func (l *StructuredLogger) LogOperation(ctx context.Context, action, resource string, duration time.Duration, err error, data ...map[string]interface{}) {
	level := LogLevelInfo
	message := fmt.Sprintf("Operation completed: %s on %s", action, resource)

	if err != nil {
		level = LogLevelError
		message = fmt.Sprintf("Operation failed: %s on %s", action, resource)
	}

	entry := l.createLogEntry(ctx, level, message, data...)
	entry.Action = action
	entry.Resource = resource
	entry.Duration = duration.String()

	if err != nil {
		entry.Error = err.Error()
	}

	l.writeLog(entry)
}

// LogBusinessEvent 记录业务事件
func (l *StructuredLogger) LogBusinessEvent(ctx context.Context, event string, data map[string]interface{}) {
	message := fmt.Sprintf("Business event: %s", event)

	if data == nil {
		data = make(map[string]interface{})
	}
	data["event"] = event

	l.log(ctx, LogLevelInfo, message, "", data)
}

// LogAPICall 记录API调用
func (l *StructuredLogger) LogAPICall(ctx context.Context, method, path string, statusCode int, duration time.Duration, userID string) {
	data := map[string]interface{}{
		"method":      method,
		"path":        path,
		"status_code": statusCode,
		"duration_ms": duration.Milliseconds(),
	}

	level := LogLevelInfo
	if statusCode >= 400 {
		level = LogLevelWarn
	}
	if statusCode >= 500 {
		level = LogLevelError
	}

	message := fmt.Sprintf("API %s %s - %d", method, path, statusCode)

	entry := l.createLogEntry(ctx, level, message, data)
	entry.UserID = userID
	entry.Duration = duration.String()

	l.writeLog(entry)
}

// LogMessageFlow 记录消息流转
func (l *StructuredLogger) LogMessageFlow(ctx context.Context, messageID, topicName, consumerID, action string, success bool, duration time.Duration, details map[string]interface{}) {
	level := LogLevelInfo
	if !success {
		level = LogLevelError
	}

	data := map[string]interface{}{
		"message_id":  messageID,
		"topic_name":  topicName,
		"action":      action,
		"success":     success,
		"duration_ms": duration.Milliseconds(),
	}

	if consumerID != "" {
		data["consumer_id"] = consumerID
	}

	// 合并详细信息
	if details != nil {
		for k, v := range details {
			data[k] = v
		}
	}

	message := fmt.Sprintf("Message %s: %s", action, messageID)
	if consumerID != "" {
		message = fmt.Sprintf("Message %s: %s (consumer: %s)", action, messageID, consumerID)
	}

	l.log(ctx, level, message, "", data)
}

// log 通用日志记录方法
func (l *StructuredLogger) log(ctx context.Context, level LogLevel, message, errorMsg string, data ...map[string]interface{}) {
	entry := l.createLogEntry(ctx, level, message, data...)
	if errorMsg != "" {
		entry.Error = errorMsg
	}
	l.writeLog(entry)
}

// createLogEntry 创建日志条目
func (l *StructuredLogger) createLogEntry(ctx context.Context, level LogLevel, message string, data ...map[string]interface{}) *LogEntry {
	entry := &LogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Level:     level,
		Component: l.component,
		Message:   message,
	}

	// 从context中提取信息
	if traceID := extractTraceID(ctx); traceID != "" {
		entry.TraceID = traceID
	}

	if userID := extractUserID(ctx); userID != "" {
		entry.UserID = userID
	}

	// 合并数据
	if len(data) > 0 && data[0] != nil {
		entry.Data = data[0]
	}

	return entry
}

// writeLog 写入日志
func (l *StructuredLogger) writeLog(entry *LogEntry) {
	switch entry.Level {
	case LogLevelDebug:
		logx.Infof("[%s] %s | component=%s | trace_id=%s | data=%+v",
			entry.Level, entry.Message, entry.Component, entry.TraceID, entry.Data)
	case LogLevelInfo:
		logx.Infof("[%s] %s | component=%s | trace_id=%s | data=%+v",
			entry.Level, entry.Message, entry.Component, entry.TraceID, entry.Data)
	case LogLevelWarn:
		logx.Errorf("[%s] %s | component=%s | trace_id=%s | error=%s | data=%+v",
			entry.Level, entry.Message, entry.Component, entry.TraceID, entry.Error, entry.Data)
	case LogLevelError:
		logx.Errorf("[%s] %s | component=%s | trace_id=%s | error=%s | data=%+v",
			entry.Level, entry.Message, entry.Component, entry.TraceID, entry.Error, entry.Data)
	case LogLevelFatal:
		logx.Severef("[%s] %s | component=%s | trace_id=%s | error=%s | data=%+v",
			entry.Level, entry.Message, entry.Component, entry.TraceID, entry.Error, entry.Data)
	}
}

// extractTraceID 从context中提取TraceID
func extractTraceID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	// 尝试从context中获取trace_id
	if traceID := ctx.Value("trace_id"); traceID != nil {
		if tid, ok := traceID.(string); ok {
			return tid
		}
	}

	// 尝试从X-Trace-Id获取
	if traceID := ctx.Value("X-Trace-Id"); traceID != nil {
		if tid, ok := traceID.(string); ok {
			return tid
		}
	}

	return ""
}

// extractUserID 从context中提取UserID
func extractUserID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	// 尝试从context中获取user_id
	if userID := ctx.Value("user_id"); userID != nil {
		if uid, ok := userID.(string); ok {
			return uid
		}
	}

	return ""
}

// 全局日志记录器实例
var (
	ProducerLogger = NewStructuredLogger("producer")
	ConsumerLogger = NewStructuredLogger("consumer")
	TopicLogger    = NewStructuredLogger("topic")
	MonitorLogger  = NewStructuredLogger("monitor")
	CleanupLogger  = NewStructuredLogger("cleanup")
	RetryLogger    = NewStructuredLogger("retry")
	APILogger      = NewStructuredLogger("api")
	QueueLogger    = NewStructuredLogger("queue")
)
