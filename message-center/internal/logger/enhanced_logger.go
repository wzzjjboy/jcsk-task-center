package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

// EnhancedLogger 增强的日志记录器
type EnhancedLogger struct {
	component string
	config    LoggerConfig
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	EnableStructured  bool                   `json:"enable_structured"`
	EnableStackTrace  bool                   `json:"enable_stack_trace"`
	EnablePerformance bool                   `json:"enable_performance"`
	MinLevel          LogLevel               `json:"min_level"`
	Fields            map[string]interface{} `json:"fields"`
}

// PerformanceThreshold 性能阈值配置
type PerformanceThreshold struct {
	Slow     time.Duration `json:"slow"`     // 慢操作阈值
	Warning  time.Duration `json:"warning"`  // 警告阈值
	Critical time.Duration `json:"critical"` // 严重阈值
}

// AuditLog 审计日志
type AuditLog struct {
	UserID     string                 `json:"user_id"`
	Action     string                 `json:"action"`
	Resource   string                 `json:"resource"`
	ResourceID string                 `json:"resource_id,omitempty"`
	Result     string                 `json:"result"` // success/failed
	Changes    map[string]interface{} `json:"changes,omitempty"`
	ClientIP   string                 `json:"client_ip,omitempty"`
	UserAgent  string                 `json:"user_agent,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
}

// MessageFlowLog 消息流转日志
type MessageFlowLog struct {
	MessageID  string                 `json:"message_id"`
	TopicName  string                 `json:"topic_name"`
	ConsumerID string                 `json:"consumer_id,omitempty"`
	Stage      string                 `json:"stage"`  // produce/consume/ack/retry
	Status     string                 `json:"status"` // success/failed/pending
	Duration   time.Duration          `json:"duration"`
	RetryCount int                    `json:"retry_count,omitempty"`
	ErrorCode  string                 `json:"error_code,omitempty"`
	ErrorMsg   string                 `json:"error_msg,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
}

// PerformanceLog 性能日志
type PerformanceLog struct {
	Operation string                 `json:"operation"`
	Component string                 `json:"component"`
	Duration  time.Duration          `json:"duration"`
	Status    string                 `json:"status"`
	CPU       float64                `json:"cpu_usage,omitempty"`
	Memory    int64                  `json:"memory_usage,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Threshold PerformanceThreshold   `json:"threshold"`
	Timestamp time.Time              `json:"timestamp"`
}

// NewEnhancedLogger 创建增强的日志记录器
func NewEnhancedLogger(component string, config ...LoggerConfig) *EnhancedLogger {
	var cfg LoggerConfig
	if len(config) > 0 {
		cfg = config[0]
	} else {
		cfg = LoggerConfig{
			EnableStructured:  true,
			EnableStackTrace:  false,
			EnablePerformance: true,
			MinLevel:          InfoLevel,
			Fields:            make(map[string]interface{}),
		}
	}

	return &EnhancedLogger{
		component: component,
		config:    cfg,
	}
}

// WithContext 返回带上下文的日志记录器
func (l *EnhancedLogger) WithContext(ctx context.Context) *EnhancedLogger {
	newLogger := *l
	if ctx != nil {
		// 从context中提取通用字段
		if traceID := extractTraceID(ctx); traceID != "" {
			newLogger.config.Fields["trace_id"] = traceID
		}
		if userID := extractUserID(ctx); userID != "" {
			newLogger.config.Fields["user_id"] = userID
		}
		if requestID := ctx.Value("request_id"); requestID != nil {
			newLogger.config.Fields["request_id"] = requestID
		}
	}
	return &newLogger
}

// WithField 添加字段
func (l *EnhancedLogger) WithField(key string, value interface{}) *EnhancedLogger {
	newLogger := *l
	newLogger.config.Fields = make(map[string]interface{})
	for k, v := range l.config.Fields {
		newLogger.config.Fields[k] = v
	}
	newLogger.config.Fields[key] = value
	return &newLogger
}

// WithFields 添加多个字段
func (l *EnhancedLogger) WithFields(fields map[string]interface{}) *EnhancedLogger {
	newLogger := *l
	newLogger.config.Fields = make(map[string]interface{})
	for k, v := range l.config.Fields {
		newLogger.config.Fields[k] = v
	}
	for k, v := range fields {
		newLogger.config.Fields[k] = v
	}
	return &newLogger
}

// Debug 记录调试日志
func (l *EnhancedLogger) Debug(ctx context.Context, msg string, args ...interface{}) {
	if l.config.MinLevel > DebugLevel {
		return
	}
	l.log(ctx, LogLevelDebug, msg, nil, args...)
}

// Info 记录信息日志
func (l *EnhancedLogger) Info(ctx context.Context, msg string, args ...interface{}) {
	if l.config.MinLevel > InfoLevel {
		return
	}
	l.log(ctx, LogLevelInfo, msg, nil, args...)
}

// Warn 记录警告日志
func (l *EnhancedLogger) Warn(ctx context.Context, msg string, args ...interface{}) {
	if l.config.MinLevel > WarnLevel {
		return
	}
	l.log(ctx, LogLevelWarn, msg, nil, args...)
}

// Error 记录错误日志
func (l *EnhancedLogger) Error(ctx context.Context, msg string, err error, args ...interface{}) {
	if l.config.MinLevel > ErrorLevel {
		return
	}
	l.log(ctx, LogLevelError, msg, err, args...)
}

// Fatal 记录致命错误日志
func (l *EnhancedLogger) Fatal(ctx context.Context, msg string, err error, args ...interface{}) {
	l.log(ctx, LogLevelFatal, msg, err, args...)
}

// LogAudit 记录审计日志
func (l *EnhancedLogger) LogAudit(ctx context.Context, auditLog *AuditLog) {
	auditLog.Timestamp = time.Now()

	entry := &LogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Level:     LogLevelInfo,
		Component: l.component,
		Message:   fmt.Sprintf("Audit: %s %s %s", auditLog.Action, auditLog.Resource, auditLog.Result),
		Data: map[string]interface{}{
			"audit_type":  "operation",
			"user_id":     auditLog.UserID,
			"action":      auditLog.Action,
			"resource":    auditLog.Resource,
			"resource_id": auditLog.ResourceID,
			"result":      auditLog.Result,
			"changes":     auditLog.Changes,
			"client_ip":   auditLog.ClientIP,
			"user_agent":  auditLog.UserAgent,
		},
	}

	l.writeStructuredLog(entry)
}

// LogMessageFlow 记录消息流转日志
func (l *EnhancedLogger) LogMessageFlow(ctx context.Context, flowLog *MessageFlowLog) {
	flowLog.Timestamp = time.Now()

	level := LogLevelInfo
	if flowLog.Status == "failed" {
		level = LogLevelError
	}

	entry := &LogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Level:     level,
		Component: l.component,
		Message:   fmt.Sprintf("Message %s: %s -> %s", flowLog.Stage, flowLog.MessageID, flowLog.Status),
		Data: map[string]interface{}{
			"flow_type":   "message",
			"message_id":  flowLog.MessageID,
			"topic_name":  flowLog.TopicName,
			"consumer_id": flowLog.ConsumerID,
			"stage":       flowLog.Stage,
			"status":      flowLog.Status,
			"duration_ms": flowLog.Duration.Milliseconds(),
			"retry_count": flowLog.RetryCount,
			"error_code":  flowLog.ErrorCode,
			"error_msg":   flowLog.ErrorMsg,
			"metadata":    flowLog.Metadata,
		},
	}

	if ctx != nil {
		if traceID := extractTraceID(ctx); traceID != "" {
			entry.TraceID = traceID
		}
	}

	l.writeStructuredLog(entry)
}

// LogPerformance 记录性能日志
func (l *EnhancedLogger) LogPerformance(ctx context.Context, perfLog *PerformanceLog) {
	if !l.config.EnablePerformance {
		return
	}

	perfLog.Timestamp = time.Now()
	perfLog.Component = l.component

	// 根据耗时确定日志级别
	level := LogLevelInfo
	if perfLog.Duration > perfLog.Threshold.Critical {
		level = LogLevelError
	} else if perfLog.Duration > perfLog.Threshold.Warning {
		level = LogLevelWarn
	} else if perfLog.Duration > perfLog.Threshold.Slow {
		level = LogLevelInfo
	} else {
		level = LogLevelDebug
	}

	entry := &LogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Level:     level,
		Component: l.component,
		Message:   fmt.Sprintf("Performance: %s completed in %v", perfLog.Operation, perfLog.Duration),
		Data: map[string]interface{}{
			"perf_type":    "operation",
			"operation":    perfLog.Operation,
			"duration_ms":  perfLog.Duration.Milliseconds(),
			"status":       perfLog.Status,
			"cpu_usage":    perfLog.CPU,
			"memory_usage": perfLog.Memory,
			"metadata":     perfLog.Metadata,
			"threshold": map[string]interface{}{
				"slow_ms":     perfLog.Threshold.Slow.Milliseconds(),
				"warning_ms":  perfLog.Threshold.Warning.Milliseconds(),
				"critical_ms": perfLog.Threshold.Critical.Milliseconds(),
			},
		},
	}

	if ctx != nil {
		if traceID := extractTraceID(ctx); traceID != "" {
			entry.TraceID = traceID
		}
	}

	l.writeStructuredLog(entry)
}

// LogSlowOperation 记录慢操作日志
func (l *EnhancedLogger) LogSlowOperation(ctx context.Context, operation string, duration time.Duration, threshold time.Duration, metadata map[string]interface{}) {
	if duration < threshold {
		return
	}

	perfLog := &PerformanceLog{
		Operation: operation,
		Duration:  duration,
		Status:    "completed",
		Metadata:  metadata,
		Threshold: PerformanceThreshold{
			Slow:     threshold,
			Warning:  threshold * 2,
			Critical: threshold * 5,
		},
	}

	l.LogPerformance(ctx, perfLog)
}

// LogAPICall 记录API调用日志
func (l *EnhancedLogger) LogAPICall(ctx context.Context, method, path string, statusCode int, duration time.Duration, userID string) {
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

	entry := &LogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Level:     level,
		Component: l.component,
		Message:   message,
		UserID:    userID,
		Data:      data,
	}

	if ctx != nil {
		if traceID := extractTraceID(ctx); traceID != "" {
			entry.TraceID = traceID
		}
	}

	l.writeStructuredLog(entry)
}

// TimedOperation 执行操作并记录耗时
func (l *EnhancedLogger) TimedOperation(ctx context.Context, operation string, fn func() error) error {
	start := time.Now()
	err := fn()
	duration := time.Since(start)

	status := "success"
	if err != nil {
		status = "failed"
	}

	// 设置默认性能阈值
	threshold := PerformanceThreshold{
		Slow:     1 * time.Second,
		Warning:  3 * time.Second,
		Critical: 10 * time.Second,
	}

	perfLog := &PerformanceLog{
		Operation: operation,
		Duration:  duration,
		Status:    status,
		Threshold: threshold,
		Metadata: map[string]interface{}{
			"has_error": err != nil,
		},
	}

	if err != nil {
		perfLog.Metadata["error"] = err.Error()
	}

	l.LogPerformance(ctx, perfLog)
	return err
}

// log 通用日志记录方法
func (l *EnhancedLogger) log(ctx context.Context, level LogLevel, msg string, err error, args ...interface{}) {
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}

	entry := &LogEntry{
		Timestamp: time.Now().Format(time.RFC3339Nano),
		Level:     level,
		Component: l.component,
		Message:   msg,
		Data:      make(map[string]interface{}),
	}

	// 添加配置的字段
	for k, v := range l.config.Fields {
		entry.Data[k] = v
	}

	// 添加错误信息
	if err != nil {
		entry.Error = err.Error()
		entry.Data["error_type"] = fmt.Sprintf("%T", err)
	}

	// 添加调用栈信息（如果启用）
	if l.config.EnableStackTrace && (level >= ErrorLevel || err != nil) {
		stack := make([]string, 0)
		for i := 2; i < 10; i++ { // 跳过当前函数和log函数
			pc, file, line, ok := runtime.Caller(i)
			if !ok {
				break
			}
			fn := runtime.FuncForPC(pc)
			if fn != nil {
				funcName := fn.Name()
				// 过滤掉框架内部调用
				if !strings.Contains(funcName, "github.com/zeromicro") &&
					!strings.Contains(funcName, "runtime.") {
					stack = append(stack, fmt.Sprintf("%s:%d %s", file, line, funcName))
				}
			}
		}
		if len(stack) > 0 {
			entry.Data["stack_trace"] = stack
		}
	}

	// 从context中提取信息
	if ctx != nil {
		if traceID := extractTraceID(ctx); traceID != "" {
			entry.TraceID = traceID
		}
		if userID := extractUserID(ctx); userID != "" {
			entry.UserID = userID
		}
	}

	if l.config.EnableStructured {
		l.writeStructuredLog(entry)
	} else {
		l.writeSimpleLog(entry)
	}
}

// writeStructuredLog 写入结构化日志
func (l *EnhancedLogger) writeStructuredLog(entry *LogEntry) {
	jsonBytes, err := json.Marshal(entry)
	if err != nil {
		logx.Errorf("Failed to marshal log entry: %v", err)
		return
	}

	switch entry.Level {
	case LogLevelDebug, LogLevelInfo:
		logx.Info(string(jsonBytes))
	case LogLevelWarn:
		logx.Error(string(jsonBytes))
	case LogLevelError:
		logx.Error(string(jsonBytes))
	case LogLevelFatal:
		logx.Severe(string(jsonBytes))
	}
}

// writeSimpleLog 写入简单格式日志
func (l *EnhancedLogger) writeSimpleLog(entry *LogEntry) {
	msg := fmt.Sprintf("[%s] [%s] [%s] %s",
		entry.Timestamp, entry.Level, entry.Component, entry.Message)

	if entry.TraceID != "" {
		msg += fmt.Sprintf(" [trace:%s]", entry.TraceID)
	}
	if entry.Error != "" {
		msg += fmt.Sprintf(" [error:%s]", entry.Error)
	}

	switch entry.Level {
	case LogLevelDebug, LogLevelInfo:
		logx.Info(msg)
	case LogLevelWarn:
		logx.Error(msg)
	case LogLevelError:
		logx.Error(msg)
	case LogLevelFatal:
		logx.Severe(msg)
	}
}

// 预定义的增强日志记录器实例
var (
	// 业务组件日志记录器
	ProducerEnhancedLogger = NewEnhancedLogger("producer")
	ConsumerEnhancedLogger = NewEnhancedLogger("consumer")
	TopicEnhancedLogger    = NewEnhancedLogger("topic")
	MessageEnhancedLogger  = NewEnhancedLogger("message")

	// 基础设施日志记录器
	QueueEnhancedLogger = NewEnhancedLogger("queue")
	DBEnhancedLogger    = NewEnhancedLogger("database")
	CacheEnhancedLogger = NewEnhancedLogger("cache")

	// 系统组件日志记录器
	MonitorEnhancedLogger = NewEnhancedLogger("monitor")
	CleanupEnhancedLogger = NewEnhancedLogger("cleanup")
	RetryEnhancedLogger   = NewEnhancedLogger("retry")
	AlertEnhancedLogger   = NewEnhancedLogger("alert")

	// API和中间件日志记录器
	APIEnhancedLogger        = NewEnhancedLogger("api")
	MiddlewareEnhancedLogger = NewEnhancedLogger("middleware")
	AuthEnhancedLogger       = NewEnhancedLogger("auth")
)

// 默认性能阈值
var DefaultPerformanceThresholds = map[string]PerformanceThreshold{
	"database": {Slow: 100 * time.Millisecond, Warning: 500 * time.Millisecond, Critical: 2 * time.Second},
	"cache":    {Slow: 10 * time.Millisecond, Warning: 50 * time.Millisecond, Critical: 200 * time.Millisecond},
	"queue":    {Slow: 50 * time.Millisecond, Warning: 200 * time.Millisecond, Critical: 1 * time.Second},
	"api":      {Slow: 200 * time.Millisecond, Warning: 1 * time.Second, Critical: 5 * time.Second},
	"message":  {Slow: 100 * time.Millisecond, Warning: 500 * time.Millisecond, Critical: 2 * time.Second},
	"default":  {Slow: 500 * time.Millisecond, Warning: 2 * time.Second, Critical: 10 * time.Second},
}

// GetPerformanceThreshold 获取性能阈值
func GetPerformanceThreshold(component string) PerformanceThreshold {
	if threshold, exists := DefaultPerformanceThresholds[component]; exists {
		return threshold
	}
	return DefaultPerformanceThresholds["default"]
}
