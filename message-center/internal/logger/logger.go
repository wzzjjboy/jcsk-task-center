package logger

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// LogLevel 日志级别
type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

// LogContext 日志上下文
type LogContext struct {
	TraceID   string                 `json:"trace_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
	Module    string                 `json:"module,omitempty"`
	Action    string                 `json:"action,omitempty"`
	Extra     map[string]interface{} `json:"extra,omitempty"`
}

// Logger 增强的日志记录器
type Logger struct {
	logx.Logger
	context LogContext
}

// NewLogger 创建新的日志记录器
func NewLogger(ctx context.Context, module string) *Logger {
	return &Logger{
		Logger: logx.WithContext(ctx),
		context: LogContext{
			Module: module,
			Extra:  make(map[string]interface{}),
		},
	}
}

// WithTraceID 设置追踪ID
func (l *Logger) WithTraceID(traceID string) *Logger {
	newLogger := *l
	newLogger.context.TraceID = traceID
	return &newLogger
}

// WithUserID 设置用户ID
func (l *Logger) WithUserID(userID string) *Logger {
	newLogger := *l
	newLogger.context.UserID = userID
	return &newLogger
}

// WithRequestID 设置请求ID
func (l *Logger) WithRequestID(requestID string) *Logger {
	newLogger := *l
	newLogger.context.RequestID = requestID
	return &newLogger
}

// WithAction 设置操作名称
func (l *Logger) WithAction(action string) *Logger {
	newLogger := *l
	newLogger.context.Action = action
	return &newLogger
}

// WithExtra 添加额外字段
func (l *Logger) WithExtra(key string, value interface{}) *Logger {
	newLogger := *l
	newLogger.context.Extra[key] = value
	return &newLogger
}

// formatMessage 格式化日志消息
func (l *Logger) formatMessage(level LogLevel, msg string, fields ...interface{}) string {
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	levelStr := l.getLevelString(level)
	
	// 构建基础消息
	message := fmt.Sprintf("[%s] [%s] [%s]", timestamp, levelStr, l.context.Module)
	
	// 添加上下文信息
	if l.context.TraceID != "" {
		message += fmt.Sprintf(" [trace:%s]", l.context.TraceID)
	}
	if l.context.RequestID != "" {
		message += fmt.Sprintf(" [req:%s]", l.context.RequestID)
	}
	if l.context.UserID != "" {
		message += fmt.Sprintf(" [user:%s]", l.context.UserID)
	}
	if l.context.Action != "" {
		message += fmt.Sprintf(" [action:%s]", l.context.Action)
	}
	
	// 添加消息内容
	if len(fields) > 0 {
		message += " " + fmt.Sprintf(msg, fields...)
	} else {
		message += " " + msg
	}
	
	// 添加额外字段
	if len(l.context.Extra) > 0 {
		message += fmt.Sprintf(" [extra:%+v]", l.context.Extra)
	}
	
	return message
}

// getLevelString 获取日志级别字符串
func (l *Logger) getLevelString(level LogLevel) string {
	switch level {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Debug 记录调试日志
func (l *Logger) Debug(msg string, fields ...interface{}) {
	l.Logger.Info(l.formatMessage(DebugLevel, msg, fields...))
}

// Info 记录信息日志
func (l *Logger) Info(msg string, fields ...interface{}) {
	l.Logger.Info(l.formatMessage(InfoLevel, msg, fields...))
}

// Warn 记录警告日志
func (l *Logger) Warn(msg string, fields ...interface{}) {
	l.Logger.Error(l.formatMessage(WarnLevel, msg, fields...))
}

// Error 记录错误日志
func (l *Logger) Error(msg string, fields ...interface{}) {
	l.Logger.Error(l.formatMessage(ErrorLevel, msg, fields...))
}

// Fatal 记录致命错误日志
func (l *Logger) Fatal(msg string, fields ...interface{}) {
	l.Logger.Error(l.formatMessage(FatalLevel, msg, fields...))
}

// LogRequest 记录请求日志
func (l *Logger) LogRequest(method, path string, params interface{}, duration time.Duration) {
	l.WithAction("request").Info("HTTP Request: %s %s, params: %+v, duration: %v", 
		method, path, params, duration)
}

// LogResponse 记录响应日志
func (l *Logger) LogResponse(statusCode int, response interface{}, duration time.Duration) {
	l.WithAction("response").Info("HTTP Response: status=%d, response: %+v, duration: %v", 
		statusCode, response, duration)
}

// LogError 记录错误日志
func (l *Logger) LogError(err error, action string, context ...interface{}) {
	logger := l.WithAction(action)
	if len(context) > 0 {
		logger = logger.WithExtra("context", context[0])
	}
	logger.Error("Error occurred: %v", err)
}

// LogBusinessOperation 记录业务操作日志
func (l *Logger) LogBusinessOperation(operation string, target string, result string, details ...interface{}) {
	logger := l.WithAction(operation).WithExtra("target", target).WithExtra("result", result)
	if len(details) > 0 {
		logger = logger.WithExtra("details", details[0])
	}
	logger.Info("Business operation: %s on %s, result: %s", operation, target, result)
}

// LogPerformance 记录性能日志
func (l *Logger) LogPerformance(operation string, duration time.Duration, details ...interface{}) {
	logger := l.WithAction("performance").WithExtra("operation", operation).WithExtra("duration", duration)
	if len(details) > 0 {
		logger = logger.WithExtra("details", details[0])
	}
	
	// 根据耗时判断日志级别
	if duration > 5*time.Second {
		logger.Error("Slow operation detected: %s took %v", operation, duration)
	} else if duration > 1*time.Second {
		logger.Warn("Operation took longer than expected: %s took %v", operation, duration)
	} else {
		logger.Info("Operation completed: %s took %v", operation, duration)
	}
}

// LogMetric 记录指标日志
func (l *Logger) LogMetric(metric string, value interface{}, tags ...map[string]string) {
	logger := l.WithAction("metric").WithExtra("metric", metric).WithExtra("value", value)
	if len(tags) > 0 {
		logger = logger.WithExtra("tags", tags[0])
	}
	logger.Info("Metric recorded: %s = %v", metric, value)
}
