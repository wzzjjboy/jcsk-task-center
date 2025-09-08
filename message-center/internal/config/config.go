package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf

	// 数据库配置
	DataSource string

	// 缓存配置
	CacheConf cache.CacheConf

	// 队列驱动配置
	QueueDrivers QueueDriversConfig

	// 监控配置
	Monitor MonitorConfig

	// 数据清理配置
	Cleanup CleanupConfig

	// 延时任务配置
	DelayTasks DelayTasksConfig

	// 重试策略配置
	Retry RetryConfig
}

// 队列驱动配置
type QueueDriversConfig struct {
	RabbitMQ RabbitMQConfig
	Kafka    KafkaConfig
	Redis    RedisConfig
}

// RabbitMQ配置
type RabbitMQConfig struct {
	URL          string
	Exchange     string
	ExchangeType string
	Durable      bool
}

// Kafka配置
type KafkaConfig struct {
	Brokers       []string
	ConsumerGroup string
	Version       string
}

// Redis配置
type RedisConfig struct {
	Addr     string
	Password string
	DB       int
	PoolSize int
}

// 监控配置
type MonitorConfig struct {
	Enabled     bool
	MetricsPath string
	AlertRules  []AlertRule
}

// 告警规则配置
type AlertRule struct {
	Name      string
	Type      string // error_rate, latency, connection_failure
	Threshold float64
	Duration  string // 持续时间，如 "5m"
	Enabled   bool
}

// 数据清理配置
type CleanupConfig struct {
	Enabled   bool
	Schedule  string // 每天凌晨2点执行
	BatchSize int

	// 各类数据的保留天数
	MessageRetentionDays       int
	MessageLogRetentionDays    int
	DelayTaskRetentionDays     int
	ProcessStatusRetentionDays int
}

// 延时任务配置
type DelayTasksConfig struct {
	Provider string // "http" 或 "mock"
	HTTP     HTTPDelayTaskConfig
}

// HTTP延时任务配置
type HTTPDelayTaskConfig struct {
	BaseURL    string
	APIKey     string
	Timeout    string // 如 "30s"
	RetryCount int
}

// 重试策略配置
type RetryConfig struct {
	MaxAttempts      int     `yaml:"max_attempts"`      // 全局最大重试次数
	DefaultIntervals []int   `yaml:"default_intervals"` // 默认重试间隔(秒)
	ExponentialBase  float64 `yaml:"exponential_base"`  // 指数退避基数
	MaxInterval      int     `yaml:"max_interval"`      // 最大重试间隔(秒)
	JitterEnabled    bool    `yaml:"jitter_enabled"`    // 是否启用抖动
}
