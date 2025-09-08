package model

import (
	"fmt"
	"time"
)

// ErrorType 错误类型枚举
type ErrorType string

const (
	ErrorTypeTimeout         ErrorType = "timeout"
	ErrorTypeConnectionError ErrorType = "connection_error"
	ErrorTypeHTTPError       ErrorType = "http_error"
	ErrorTypeParseError      ErrorType = "parse_error"
	ErrorTypeUnknown         ErrorType = "unknown"
)

// ExecutionLog 执行日志模型
type ExecutionLog struct {
	// 基础信息
	ID     string `json:"id" db:"id" gorm:"primaryKey;size:64"`
	TaskID string `json:"task_id" db:"task_id" gorm:"size:64;not null;index"`

	// 执行信息
	ExecuteTime   time.Time `json:"execute_time" db:"execute_time" gorm:"autoCreateTime;index"`
	AttemptNumber int       `json:"attempt_number" db:"attempt_number" gorm:"not null"`

	// HTTP请求信息
	RequestURL     string  `json:"request_url" db:"request_url" gorm:"size:1024"`
	RequestMethod  string  `json:"request_method" db:"request_method" gorm:"size:10"`
	RequestHeaders JSONMap `json:"request_headers" db:"request_headers" gorm:"type:json"`
	RequestBody    string  `json:"request_body" db:"request_body" gorm:"type:text"`

	// HTTP响应信息
	ResponseCode    int     `json:"response_code" db:"response_code" gorm:"index"`
	ResponseHeaders JSONMap `json:"response_headers" db:"response_headers" gorm:"type:json"`
	ResponseBody    string  `json:"response_body" db:"response_body" gorm:"type:text"`

	// 执行结果
	Duration    int64 `json:"duration" db:"duration"` // 毫秒
	IsSuccess   bool  `json:"is_success" db:"is_success" gorm:"index"`
	ShouldRetry bool  `json:"should_retry" db:"should_retry"`

	// 错误信息
	ErrorMessage string    `json:"error_message" db:"error_message" gorm:"type:text"`
	ErrorType    ErrorType `json:"error_type" db:"error_type" gorm:"type:enum('timeout','connection_error','http_error','parse_error','unknown')"`
	ErrorCode    string    `json:"error_code" db:"error_code" gorm:"size:50"`

	// 网络信息
	RemoteAddr       string `json:"remote_addr" db:"remote_addr" gorm:"size:45"`
	DNSLookupTime    int64  `json:"dns_lookup_time" db:"dns_lookup_time"`       // 毫秒
	TCPConnectTime   int64  `json:"tcp_connect_time" db:"tcp_connect_time"`     // 毫秒
	TLSHandshakeTime int64  `json:"tls_handshake_time" db:"tls_handshake_time"` // 毫秒

	// 时间戳
	CreatedAt time.Time `json:"created_at" db:"created_at" gorm:"autoCreateTime"`

	// 关联数据
	Task *Task `json:"task,omitempty" gorm:"foreignKey:TaskID"`
}

// GetDurationSeconds 获取执行时间（秒）
func (el *ExecutionLog) GetDurationSeconds() float64 {
	return float64(el.Duration) / 1000.0
}

// IsHTTPError 判断是否为HTTP错误
func (el *ExecutionLog) IsHTTPError() bool {
	return el.ResponseCode >= 400
}

// IsServerError 判断是否为服务器错误
func (el *ExecutionLog) IsServerError() bool {
	return el.ResponseCode >= 500
}

// GetStatusCodeGroup 获取状态码分组
func (el *ExecutionLog) GetStatusCodeGroup() int {
	if el.ResponseCode == 0 {
		return 0
	}
	return el.ResponseCode / 100
}

// IsClientError 判断是否为客户端错误
func (el *ExecutionLog) IsClientError() bool {
	return el.ResponseCode >= 400 && el.ResponseCode < 500
}

// IsSuccessful 判断是否为成功响应
func (el *ExecutionLog) IsSuccessful() bool {
	return el.ResponseCode >= 200 && el.ResponseCode < 300
}

// GetTotalNetworkTime 获取总网络时间
func (el *ExecutionLog) GetTotalNetworkTime() int64 {
	return el.DNSLookupTime + el.TCPConnectTime + el.TLSHandshakeTime
}

// HasNetworkTiming 检查是否有网络时间统计
func (el *ExecutionLog) HasNetworkTiming() bool {
	return el.DNSLookupTime > 0 || el.TCPConnectTime > 0 || el.TLSHandshakeTime > 0
}

// GetErrorSummary 获取错误摘要
func (el *ExecutionLog) GetErrorSummary() string {
	if el.IsSuccess {
		return "success"
	}

	if el.ErrorMessage != "" {
		return el.ErrorMessage
	}

	if el.ResponseCode > 0 {
		return fmt.Sprintf("HTTP %d", el.ResponseCode)
	}

	return "unknown error"
}
