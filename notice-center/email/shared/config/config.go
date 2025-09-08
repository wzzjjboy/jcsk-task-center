package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/rest"
)

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host         string `json:",default=localhost"`
	Port         int    `json:",default=3306"`
	User         string `json:",default=root"`
	Password     string `json:",optional"`
	Database     string `json:",default=email_service"`
	MaxOpenConns int    `json:",default=100"`
	MaxIdleConns int    `json:",default=10"`
	MaxLifetime  int    `json:",default=3600"` // 秒
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host     string `json:",default=localhost"`
	Port     int    `json:",default=6379"`
	Password string `json:",optional"`
	DB       int    `json:",default=0"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `json:",default=info"`
	Encoding   string `json:",default=json"`
	OutputPath string `json:",default=stdout"`
	MaxSize    int    `json:",default=100"` // MB
	MaxBackups int    `json:",default=5"`
	MaxAge     int    `json:",default=30"` // 天
}

// PrometheusConfig Prometheus配置
type PrometheusConfig struct {
	Host string `json:",default=localhost"`
	Port int    `json:",default=9090"`
	Path string `json:",default=/metrics"`
}

// DefaultAccountConfig 默认邮件账号配置
type DefaultAccountConfig struct {
	Name       string `json:",optional"`
	Platform   string `json:",optional"`
	Host       string `json:",optional"`
	Port       int    `json:",optional"`
	Username   string `json:",optional"`
	Password   string `json:",optional"`
	EnableSSL  bool   `json:",default=true"`
	Weight     int    `json:",default=100"`
	MaxPerHour int    `json:",default=100"`
}

// EmailConfig 邮件配置
type EmailConfig struct {
	DefaultTimeout int                  `json:",default=30"` // 秒
	MaxRetries     int                  `json:",default=3"`
	RetryInterval  int                  `json:",default=60"` // 秒
	DefaultAccount DefaultAccountConfig `json:",optional"`
}

// DelayTaskConfig 延时任务服务配置
type DelayTaskConfig struct {
	BaseURL string `json:",default=http://localhost:8090"`
	Timeout int    `json:",default=30"` // 秒
	APIKey  string `json:",optional"`
}

// MessageCenterConfig 消息中心配置
type MessageCenterConfig struct {
	BaseURL    string `json:",default=http://localhost:8091"`
	Timeout    int    `json:",default=30"` // 秒
	APIKey     string `json:",optional"`
	Topic      string `json:",default=email_tasks"`
	RetryTimes int    `json:",default=3"`
}

// GrafanaConfig Grafana配置
type GrafanaConfig struct {
	Host     string `json:",default=localhost"`
	Port     int    `json:",default=3000"`
	Username string `json:",default=admin"`
	Password string `json:",default=admin"`
}

// BaseConfig 基础配置
type BaseConfig struct {
	rest.RestConf
	Database      DatabaseConfig      `json:"database"`
	Cache         cache.CacheConf     `json:"cache"`
	Redis         RedisConfig         `json:"redis"`
	Log           LogConfig           `json:"log"`
	Prometheus    PrometheusConfig    `json:"prometheus"`
	Email         EmailConfig         `json:"email"`
	DelayTask     DelayTaskConfig     `json:"delay_task"`
	MessageCenter MessageCenterConfig `json:"message_center"`
	Grafana       GrafanaConfig       `json:"grafana"`
}
