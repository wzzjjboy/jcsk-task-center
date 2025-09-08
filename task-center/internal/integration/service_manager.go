package integration

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"gopkg.in/yaml.v3"
)

// TestConfig 测试配置结构
type TestConfig struct {
	Name string `yaml:"Name"`
	Host string `yaml:"Host"`
	Port int    `yaml:"Port"`
	Mode string `yaml:"Mode"`

	Database struct {
		Driver          string `yaml:"driver"`
		DSN             string `yaml:"dsn"`
		MaxOpenConns    int    `yaml:"max_open_conns"`
		MaxIdleConns    int    `yaml:"max_idle_conns"`
		ConnMaxLifetime string `yaml:"conn_max_lifetime"`
		ConnMaxIdleTime string `yaml:"conn_max_idle_time"`
	} `yaml:"database"`

	Redis struct {
		Addr         string `yaml:"addr"`
		Password     string `yaml:"password"`
		DB           int    `yaml:"db"`
		PoolSize     int    `yaml:"pool_size"`
		MinIdleConns int    `yaml:"min_idle_conns"`
		DialTimeout  string `yaml:"dial_timeout"`
		ReadTimeout  string `yaml:"read_timeout"`
		WriteTimeout string `yaml:"write_timeout"`
		PoolTimeout  string `yaml:"pool_timeout"`
		IdleTimeout  string `yaml:"idle_timeout"`
	} `yaml:"redis"`

	Asynq struct {
		Concurrency         int            `yaml:"concurrency"`
		Queues              map[string]int `yaml:"queues"`
		RetryDelayFunc      string         `yaml:"retry_delay_func"`
		HealthCheckInterval string         `yaml:"health_check_interval"`
	} `yaml:"asynq"`

	Scheduler struct {
		RetryInterval   int `yaml:"retry_interval"`
		CheckInterval   int `yaml:"check_interval"`
		MonitorInterval int `yaml:"monitor_interval"`
		MaxConcurrency  int `yaml:"max_concurrency"`
	} `yaml:"scheduler"`

	Metrics struct {
		Enabled         bool   `yaml:"enabled"`
		Path            string `yaml:"path"`
		UpdateInterval  string `yaml:"update_interval"`
		RetentionPeriod string `yaml:"retention_period"`
	} `yaml:"metrics"`

	Alert struct {
		Enabled bool        `yaml:"enabled"`
		Rules   interface{} `yaml:"rules,omitempty"`
	} `yaml:"alert"`

	Cleanup struct {
		Enabled bool `yaml:"enabled"`
	} `yaml:"cleanup"`
}

// RealServiceManager 真实服务管理器
type RealServiceManager struct {
	configPath string
	serverCmd  *exec.Cmd
	serverPort int
	healthURL  string
	isRunning  bool
	workDir    string
}

// NewRealServiceManager 创建新的服务管理器
func NewRealServiceManager() *RealServiceManager {
	workDir, _ := os.Getwd()
	// 如果当前在integration目录下，需要回到项目根目录
	if filepath.Base(workDir) == "integration" {
		workDir = filepath.Dir(filepath.Dir(workDir))
	}
	return &RealServiceManager{
		serverPort: 8888, // 使用配置文件中的端口
		healthURL:  "http://localhost:8888/api/v1/health",
		workDir:    workDir,
	}
}

// StartService 启动真实服务
func (rsm *RealServiceManager) StartService() error {
	// 1. 使用现有的配置文件并修改模式
	configFile := filepath.Join(rsm.workDir, "etc", "integration_test.yaml")
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return fmt.Errorf("config file not found: %s", configFile)
	}

	// 创建测试专用的配置文件
	testConfigFile := filepath.Join(rsm.workDir, "test_config_e2e.yaml")
	if err := rsm.createTestConfigFromBase(configFile, testConfigFile); err != nil {
		return fmt.Errorf("failed to create test config: %w", err)
	}

	rsm.configPath = testConfigFile

	// 2. 构建服务（如果需要）
	if err := rsm.buildService(); err != nil {
		return fmt.Errorf("failed to build service: %w", err)
	}

	// 3. 启动真实服务
	binaryPath := filepath.Join(rsm.workDir, "bin", "callbacktasksystemapi")
	rsm.serverCmd = exec.Command(binaryPath, "-f", testConfigFile)

	// 设置环境变量
	rsm.serverCmd.Env = append(os.Environ(),
		"GO_ENV=test",
		"LOG_LEVEL=debug",
	)

	// 重要：输出日志用于分析
	rsm.serverCmd.Stdout = os.Stdout
	rsm.serverCmd.Stderr = os.Stderr
	rsm.serverCmd.Dir = rsm.workDir

	if err := rsm.serverCmd.Start(); err != nil {
		return fmt.Errorf("failed to start service: %w", err)
	}

	// 4. 等待服务就绪
	return rsm.waitForServiceReady()
}

// StopService 停止服务
func (rsm *RealServiceManager) StopService() error {
	if rsm.serverCmd == nil || !rsm.isRunning {
		return nil
	}

	// 优雅关闭
	if err := rsm.serverCmd.Process.Signal(syscall.SIGTERM); err != nil {
		// 如果优雅关闭失败，强制杀死
		rsm.serverCmd.Process.Kill()
	}

	// 等待进程结束
	rsm.serverCmd.Wait()
	rsm.isRunning = false

	// 清理配置文件
	if rsm.configPath != "" {
		os.Remove(rsm.configPath)
	}

	return nil
}

// createTestConfigFromBase 从基础配置文件创建测试配置
func (rsm *RealServiceManager) createTestConfigFromBase(baseConfigFile, testConfigFile string) error {
	// 直接创建一个完整的测试配置（使用PascalCase字段名）
	configContent := `Name: CallbackTaskSystemApi
Host: 0.0.0.0
Port: 8888
Mode: test

Database:
  driver: mysql
  dsn: root:root123@tcp(localhost:3306)/callback_task_system_test?charset=utf8mb4&parseTime=True&loc=Local
  max_open_conns: 10
  max_idle_conns: 5
  conn_max_lifetime: 3600s
  conn_max_idle_time: 600s

Redis:
  addr: localhost:6379
  password: ""
  db: 15
  pool_size: 5
  min_idle_conns: 2
  dial_timeout: 5s
  read_timeout: 3s
  write_timeout: 3s
  pool_timeout: 4s
  idle_timeout: 300s

Asynq:
  concurrency: 5
  queues:
    callback: 3
    cleanup: 1
    retry: 2
  retry_delay_func: exponential
  health_check_interval: 30s

Scheduler:
  retry_interval: 1
  check_interval: 5
  monitor_interval: 30
  max_concurrency: 10

Metrics:
  enabled: true
  path: /metrics
  update_interval: 10s
  retention_period: 1h

Alert:
  enabled: false
  rules: []

Cleanup:
  enabled: false
  schedule: "0 2 * * *"
  task_retention_days: 30
  log_retention_days: 7
  metric_retention_days: 30
  batch_size: 1000
`

	// 写入测试配置文件
	return os.WriteFile(testConfigFile, []byte(configContent), 0644)
}

// IsRunning 检查服务是否运行
func (rsm *RealServiceManager) IsRunning() bool {
	return rsm.isRunning
}

// GetBaseURL 获取服务基础URL
func (rsm *RealServiceManager) GetBaseURL() string {
	return fmt.Sprintf("http://localhost:%d", rsm.serverPort)
}

// generateTestConfig 生成测试配置
func (rsm *RealServiceManager) generateTestConfig() *TestConfig {
	config := &TestConfig{
		Name: "callback-task-system-test",
		Host: "localhost",
		Port: rsm.serverPort,
		Mode: "test", // 设置为测试模式，允许本地IP
	}

	config.Database.Driver = "mysql"
	config.Database.DSN = "root:root123@tcp(localhost:3306)/callback_task_system_test?charset=utf8mb4&parseTime=True&loc=Local"
	config.Database.MaxOpenConns = 10
	config.Database.MaxIdleConns = 5
	config.Database.ConnMaxLifetime = "3600s"
	config.Database.ConnMaxIdleTime = "600s"

	config.Redis.Addr = "localhost:6379"
	config.Redis.Password = ""
	config.Redis.DB = 15
	config.Redis.PoolSize = 5
	config.Redis.MinIdleConns = 2
	config.Redis.DialTimeout = "5s"
	config.Redis.ReadTimeout = "3s"
	config.Redis.WriteTimeout = "3s"
	config.Redis.PoolTimeout = "4s"
	config.Redis.IdleTimeout = "300s"

	config.Asynq.Concurrency = 5
	config.Asynq.Queues = map[string]int{
		"callback": 3,
		"retry":    2,
		"cleanup":  1,
	}
	config.Asynq.RetryDelayFunc = "exponential"
	config.Asynq.HealthCheckInterval = "30s"

	config.Scheduler.RetryInterval = 1
	config.Scheduler.CheckInterval = 5
	config.Scheduler.MonitorInterval = 30
	config.Scheduler.MaxConcurrency = 10

	config.Metrics.Enabled = true
	config.Metrics.Path = "/metrics"
	config.Metrics.UpdateInterval = "10s"
	config.Metrics.RetentionPeriod = "1h"

	config.Alert.Enabled = false
	config.Cleanup.Enabled = false

	return config
}

// writeConfigFile 写入配置文件
func (rsm *RealServiceManager) writeConfigFile(config *TestConfig) (string, error) {
	// 创建临时配置文件
	configFile := filepath.Join(rsm.workDir, "test_config.yaml")

	data, err := yaml.Marshal(config)
	if err != nil {
		return "", err
	}

	err = os.WriteFile(configFile, data, 0644)
	if err != nil {
		return "", err
	}

	return configFile, nil
}

// buildService 构建服务
func (rsm *RealServiceManager) buildService() error {
	// 检查预构建的二进制文件是否存在
	binaryPath := filepath.Join(rsm.workDir, "bin", "callbacktasksystemapi")
	if _, err := os.Stat(binaryPath); err == nil {
		return nil // 文件存在，直接使用
	}

	return fmt.Errorf("binary file not found: %s", binaryPath)
}

// waitForServiceReady 等待服务就绪
func (rsm *RealServiceManager) waitForServiceReady() error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 5 * time.Second}

	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("service failed to start within 60 seconds")
		default:
			resp, err := client.Get(rsm.healthURL)
			if err == nil && resp.StatusCode == 200 {
				resp.Body.Close()
				rsm.isRunning = true
				return nil
			}
			if resp != nil {
				resp.Body.Close()
			}
			time.Sleep(1 * time.Second)
		}
	}
}

// RestartService 重启服务
func (rsm *RealServiceManager) RestartService() error {
	if err := rsm.StopService(); err != nil {
		return fmt.Errorf("failed to stop service: %w", err)
	}

	// 等待一下确保端口释放
	time.Sleep(2 * time.Second)

	return rsm.StartService()
}

// GetLogs 获取服务日志（如果有日志文件的话）
func (rsm *RealServiceManager) GetLogs() ([]byte, error) {
	logFile := filepath.Join(rsm.workDir, "logs", "app.log")
	if _, err := os.Stat(logFile); os.IsNotExist(err) {
		return nil, fmt.Errorf("log file not found: %s", logFile)
	}

	return os.ReadFile(logFile)
}

// WaitForShutdown 等待服务关闭
func (rsm *RealServiceManager) WaitForShutdown() error {
	if rsm.serverCmd == nil {
		return nil
	}

	return rsm.serverCmd.Wait()
}
