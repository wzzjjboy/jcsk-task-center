package config

import (
	"time"

	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf

	// 数据库配置
	Database DatabaseConfig `json:"database"`

	// Redis配置
	Redis RedisConfig `json:"redis"`

	// Asynq配置
	Asynq AsynqConfig `json:"asynq"`

	// 调度器配置
	Scheduler SchedulerConfig `json:"scheduler"`

	// 监控配置
	Metrics MetricsConfig `json:"metrics"`

	// 告警配置
	Alert AlertConfig `json:"alert"`

	// 数据清理配置
	Cleanup CleanupConfig `json:"cleanup"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Driver          string        `json:"driver"`
	DSN             string        `json:"dsn"`
	MaxOpenConns    int           `json:"max_open_conns"`
	MaxIdleConns    int           `json:"max_idle_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `json:"conn_max_idle_time"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Addr         string        `json:"addr"`
	Password     string        `json:"password"`
	DB           int           `json:"db"`
	PoolSize     int           `json:"pool_size"`
	MinIdleConns int           `json:"min_idle_conns"`
	DialTimeout  time.Duration `json:"dial_timeout"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
}

// AsynqConfig Asynq配置
type AsynqConfig struct {
	Concurrency         int            `json:"concurrency"`
	Queues              map[string]int `json:"queues"`
	RetryDelayFunc      string         `json:"retry_delay_func"`
	HealthCheckInterval time.Duration  `json:"health_check_interval"`
}

// MetricsConfig 监控配置
type MetricsConfig struct {
	Enabled         bool          `json:"enabled"`
	Path            string        `json:"path"`
	UpdateInterval  time.Duration `json:"update_interval"`
	RetentionPeriod time.Duration `json:"retention_period"`
}

// AlertConfig 告警配置
type AlertConfig struct {
	Enabled  bool               `json:"enabled"`
	Email    *EmailConfig       `json:"email,omitempty"`
	DingTalk *DingTalkConfig    `json:"dingtalk,omitempty"`
	Rules    []*AlertRuleConfig `json:"rules,omitempty"`
}

// EmailConfig 邮件告警配置
type EmailConfig struct {
	SMTPHost  string   `json:"smtp_host"`
	SMTPPort  int      `json:"smtp_port"`
	Username  string   `json:"username"`
	Password  string   `json:"password"`
	From      string   `json:"from"`
	To        []string `json:"to"`
	Subject   string   `json:"subject"`
	EnableTLS bool     `json:"enable_tls"`
	Timeout   int      `json:"timeout"`
}

// DingTalkConfig 钉钉告警配置
type DingTalkConfig struct {
	WebhookURL string   `json:"webhook_url"`
	Secret     string   `json:"secret"`
	AtMobiles  []string `json:"at_mobiles"`
	AtUserIds  []string `json:"at_user_ids"`
	IsAtAll    bool     `json:"is_at_all"`
	Timeout    int      `json:"timeout"`
}

// AlertRuleConfig 告警规则配置
type AlertRuleConfig struct {
	Name      string          `json:"name"`
	Type      string          `json:"type"`
	Level     string          `json:"level"`
	Condition *AlertCondition `json:"condition"`
	Enabled   bool            `json:"enabled"`
	Handlers  []string        `json:"handlers"`
	Throttle  *ThrottleConfig `json:"throttle,omitempty"`
}

// AlertCondition 告警条件
type AlertCondition struct {
	Metric    string  `json:"metric"`
	Operator  string  `json:"operator"`
	Threshold float64 `json:"threshold"`
	Duration  int     `json:"duration"`
}

// ThrottleConfig 限流配置
type ThrottleConfig struct {
	Interval int `json:"interval"`
	MaxCount int `json:"max_count"`
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	RetryInterval   int `json:"retry_interval"`   // 重试处理间隔（秒）
	CheckInterval   int `json:"check_interval"`   // 待处理任务检查间隔（秒）
	MonitorInterval int `json:"monitor_interval"` // 状态监控间隔（秒）
	MaxConcurrency  int `json:"max_concurrency"`  // 最大并发数
}

// CleanupConfig 数据清理配置
type CleanupConfig struct {
	Enabled             bool   `json:"enabled"`
	Schedule            string `json:"schedule"`
	TaskRetentionDays   int    `json:"task_retention_days"`
	LogRetentionDays    int    `json:"log_retention_days"`
	MetricRetentionDays int    `json:"metric_retention_days"`
	BatchSize           int    `json:"batch_size"`
}
