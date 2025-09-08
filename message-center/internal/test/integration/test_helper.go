package integration

import (
	"database/sql"
	"fmt"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
)

// TestDBHelper 测试数据库辅助工具
type TestDBHelper struct {
	db     *sql.DB
	dbName string
}

// NewTestDBHelper 创建测试数据库辅助工具
func NewTestDBHelper(t *testing.T) *TestDBHelper {
	dbHost := getEnvOrDefault("DB_HOST", "localhost")
	dbPort := getEnvOrDefault("DB_PORT", "3306")
	dbUser := getEnvOrDefault("DB_USER", "root")
	dbPassword := getEnvOrDefault("DB_PASSWORD", "root123")
	dbName := "message_center_test"

	// 首先连接到MySQL服务器（不指定数据库）
	rootDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/?charset=utf8mb4&parseTime=true&loc=Local",
		dbUser, dbPassword, dbHost, dbPort)

	rootDB, err := sql.Open("mysql", rootDSN)
	require.NoError(t, err, "Failed to connect to MySQL server")

	err = rootDB.Ping()
	require.NoError(t, err, "Failed to ping MySQL server")

	// 创建测试数据库（如果不存在）
	_, err = rootDB.Exec(fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
	require.NoError(t, err, "Failed to create test database")

	rootDB.Close()

	// 连接到测试数据库
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	db, err := sql.Open("mysql", dsn)
	require.NoError(t, err, "Failed to connect to test database")

	err = db.Ping()
	require.NoError(t, err, "Failed to ping test database")

	helper := &TestDBHelper{
		db:     db,
		dbName: dbName,
	}

	// 创建表结构（如果不存在）
	helper.createTablesIfNotExist(t)

	return helper
}

// Close 关闭数据库连接
func (h *TestDBHelper) Close() {
	if h.db != nil {
		h.db.Close()
	}
}

// createTablesIfNotExist 创建表结构（如果不存在）
func (h *TestDBHelper) createTablesIfNotExist(t *testing.T) {
	// 定义所有表的创建语句
	tables := []string{
		// 1. Topic表
		`CREATE TABLE IF NOT EXISTS topics (
			id VARCHAR(64) NOT NULL COMMENT '主题ID',
			name VARCHAR(255) NOT NULL COMMENT '主题名称',
			queue_driver VARCHAR(50) NOT NULL COMMENT '队列驱动类型',
			max_retry_count INT DEFAULT 3 COMMENT '最大重试次数',
			retry_intervals JSON COMMENT '重试间隔配置',
			status VARCHAR(20) DEFAULT 'active' COMMENT '状态',
			description TEXT COMMENT '主题描述',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			UNIQUE KEY uk_name (name)
		)`,

		// 2. 消费者表
		`CREATE TABLE IF NOT EXISTS consumers (
			id VARCHAR(64) NOT NULL COMMENT '消费者ID',
			topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
			name VARCHAR(255) NOT NULL COMMENT '消费者名称',
			callback_url VARCHAR(500) NOT NULL COMMENT '回调URL',
			headers JSON COMMENT '回调请求头',
			timeout INT DEFAULT 30 COMMENT '超时时间(秒)',
			status VARCHAR(20) DEFAULT 'active' COMMENT '状态',
			description TEXT COMMENT '消费者描述',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_topic_id (topic_id),
			KEY idx_status (status)
		)`,

		// 3. 消息表
		`CREATE TABLE IF NOT EXISTS messages (
			id VARCHAR(64) NOT NULL COMMENT '消息ID',
			topic_id VARCHAR(64) NOT NULL COMMENT '主题ID',
			content TEXT NOT NULL COMMENT '消息内容',
			headers JSON COMMENT '消息头',
			trace_id VARCHAR(64) COMMENT '追踪ID',
			status VARCHAR(20) DEFAULT 'pending' COMMENT '状态',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_topic_id (topic_id),
			KEY idx_status (status),
			KEY idx_created_at (created_at)
		)`,

		// 4. 消息日志表
		`CREATE TABLE IF NOT EXISTS message_logs (
			id VARCHAR(64) NOT NULL COMMENT '日志ID',
			message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
			consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
			action VARCHAR(50) NOT NULL COMMENT '操作类型',
			status VARCHAR(20) NOT NULL COMMENT '状态',
			error_message TEXT COMMENT '错误信息',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_message_id (message_id),
			KEY idx_consumer_id (consumer_id),
			KEY idx_created_at (created_at)
		)`,

		// 5. 消息处理状态表
		`CREATE TABLE IF NOT EXISTS message_process_status (
			id VARCHAR(64) NOT NULL COMMENT '状态ID',
			message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
			consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
			status VARCHAR(20) NOT NULL COMMENT '处理状态',
			retry_count INT DEFAULT 0 COMMENT '重试次数',
			last_retry_at TIMESTAMP COMMENT '最后重试时间',
			error_message TEXT COMMENT '错误信息',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			UNIQUE KEY uk_message_consumer (message_id, consumer_id),
			KEY idx_status (status)
		)`,

		// 6. 延时任务表
		`CREATE TABLE IF NOT EXISTS delay_tasks (
			id VARCHAR(64) NOT NULL COMMENT '任务ID',
			message_id VARCHAR(64) NOT NULL COMMENT '消息ID',
			consumer_id VARCHAR(64) NOT NULL COMMENT '消费者ID',
			external_task_id VARCHAR(255) COMMENT '外部任务ID',
			retry_count INT DEFAULT 0 COMMENT '重试次数',
			scheduled_at TIMESTAMP NOT NULL COMMENT '计划执行时间',
			status VARCHAR(20) DEFAULT 'pending' COMMENT '状态',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_scheduled_at (scheduled_at),
			KEY idx_status (status),
			KEY idx_external_task_id (external_task_id)
		)`,

		// 7. 数据清理配置表
		`CREATE TABLE IF NOT EXISTS cleanup_configs (
			id VARCHAR(64) NOT NULL COMMENT '配置ID',
			data_type VARCHAR(50) NOT NULL COMMENT '数据类型',
			retention_days INT NOT NULL COMMENT '保留天数',
			enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
			last_cleanup_at TIMESTAMP COMMENT '上次清理时间',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			UNIQUE KEY uk_data_type (data_type)
		)`,

		// 8. 清理统计表
		`CREATE TABLE IF NOT EXISTS cleanup_stats (
			id VARCHAR(64) NOT NULL COMMENT '统计ID',
			data_type VARCHAR(50) NOT NULL COMMENT '数据类型',
			deleted_count INT NOT NULL COMMENT '删除数量',
			duration_ms INT NOT NULL COMMENT '执行时长(毫秒)',
			success BOOLEAN NOT NULL COMMENT '是否成功',
			error_message TEXT COMMENT '错误信息',
			start_time TIMESTAMP NOT NULL COMMENT '开始时间',
			end_time TIMESTAMP NOT NULL COMMENT '结束时间',
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (id),
			KEY idx_data_type (data_type),
			KEY idx_start_time (start_time)
		)`,
	}

	// 逐个执行表创建语句
	for i, sql := range tables {
		_, err := h.db.Exec(sql)
		require.NoError(t, err, "Failed to create table %d", i+1)
	}
}

// CleanupTestData 清理测试数据
func (h *TestDBHelper) CleanupTestData(t *testing.T) {
	// 清理所有表数据
	tables := []string{
		"cleanup_stats",
		"delay_tasks",
		"message_process_status",
		"message_logs",
		"messages",
		"consumers",
		"topics",
		"cleanup_configs",
	}

	// 禁用外键检查
	_, err := h.db.Exec("SET FOREIGN_KEY_CHECKS = 0")
	require.NoError(t, err)

	// 清理表数据
	for _, table := range tables {
		_, err := h.db.Exec(fmt.Sprintf("TRUNCATE TABLE %s", table))
		require.NoError(t, err, "Failed to truncate table %s", table)
	}

	// 启用外键检查
	_, err = h.db.Exec("SET FOREIGN_KEY_CHECKS = 1")
	require.NoError(t, err)

	// 插入基础测试数据
	h.insertBasicTestData(t)
}

// insertBasicTestData 插入基础测试数据
func (h *TestDBHelper) insertBasicTestData(t *testing.T) {
	// 插入测试Topic
	_, err := h.db.Exec(`
		INSERT INTO topics (id, name, queue_driver, max_retry_count, retry_intervals, status, description, created_at, updated_at) VALUES
		('topic-001', 'test-topic-001', 'redis', 3, '[1,5,10]', 'active', 'Test topic 1', NOW(), NOW()),
		('topic-002', 'test-topic-002', 'redis', 5, '[1,3,5,10,30]', 'active', 'Test topic 2', NOW(), NOW())
	`)
	require.NoError(t, err, "Failed to insert test topics")

	// 插入测试Consumer
	_, err = h.db.Exec(`
		INSERT INTO consumers (id, topic_id, name, callback_url, headers, timeout, status, description, created_at, updated_at) VALUES
		('consumer-001', 'topic-001', 'test-consumer-001', 'http://localhost:9001/webhook', '{}', 30, 'active', 'Test consumer 1', NOW(), NOW()),
		('consumer-002', 'topic-001', 'test-consumer-002', 'http://localhost:9002/webhook', '{}', 30, 'active', 'Test consumer 2', NOW(), NOW())
	`)
	require.NoError(t, err, "Failed to insert test consumers")

	// 插入清理配置
	_, err = h.db.Exec(`
		INSERT INTO cleanup_configs (id, data_type, retention_days, enabled, created_at, updated_at) VALUES
		('cleanup-001', 'messages', 30, true, NOW(), NOW()),
		('cleanup-002', 'message_logs', 30, true, NOW(), NOW()),
		('cleanup-003', 'delay_tasks', 7, true, NOW(), NOW())
	`)
	require.NoError(t, err, "Failed to insert cleanup configs")
}

// GetTopicCount 获取Topic数量
func (h *TestDBHelper) GetTopicCount(t *testing.T) int {
	var count int
	err := h.db.QueryRow("SELECT COUNT(*) FROM topics").Scan(&count)
	require.NoError(t, err)
	return count
}

// GetConsumerCount 获取Consumer数量
func (h *TestDBHelper) GetConsumerCount(t *testing.T) int {
	var count int
	err := h.db.QueryRow("SELECT COUNT(*) FROM consumers").Scan(&count)
	require.NoError(t, err)
	return count
}

// GetMessageCount 获取Message数量
func (h *TestDBHelper) GetMessageCount(t *testing.T) int {
	var count int
	err := h.db.QueryRow("SELECT COUNT(*) FROM messages").Scan(&count)
	require.NoError(t, err)
	return count
}

// getEnvOrDefault 获取环境变量或默认值
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
