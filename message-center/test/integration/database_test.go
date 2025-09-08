package integration

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

// TestDatabaseConnection 测试数据库连接
func TestDatabaseConnection(t *testing.T) {
	// 使用测试配置
	dataSource := "root:root123@tcp(localhost:3306)/message_center?charset=utf8mb4&parseTime=true&loc=Local"

	// 测试直接数据库连接
	t.Run("Direct Database Connection", func(t *testing.T) {
		db, err := sql.Open("mysql", dataSource)
		require.NoError(t, err)
		defer db.Close()

		// 测试连接
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err = db.PingContext(ctx)
		if err != nil {
			t.Skipf("Database connection failed: %v. Skipping database tests.", err)
			return
		}

		assert.NoError(t, err, "Database should be accessible")
	})

	// 测试sqlx连接
	t.Run("Sqlx Connection", func(t *testing.T) {
		conn := sqlx.NewMysql(dataSource)

		// 测试简单查询
		var count int
		err := conn.QueryRowCtx(context.Background(), &count, "SELECT 1")
		if err != nil {
			t.Skipf("Sqlx connection failed: %v. Skipping sqlx tests.", err)
			return
		}

		assert.NoError(t, err)
		assert.Equal(t, 1, count)
	})
}

// TestDatabaseModels 测试数据库模型基本功能
func TestDatabaseModels(t *testing.T) {
	// 使用测试配置
	dataSource := "root:root123@tcp(localhost:3306)/message_center?charset=utf8mb4&parseTime=true&loc=Local"
	conn := sqlx.NewMysql(dataSource)

	// 测试连接
	var testCount int
	err := conn.QueryRowCtx(context.Background(), &testCount, "SELECT 1")
	if err != nil {
		t.Skipf("Database connection failed: %v. Skipping model tests.", err)
		return
	}

	t.Log("Database connection successful, testing basic model functionality")

	// 测试基本的数据库查询功能
	t.Run("Basic Database Queries", func(t *testing.T) {
		// 测试topics表查询
		var topicCount int
		err := conn.QueryRowCtx(context.Background(), &topicCount, "SELECT COUNT(*) FROM topics")
		if err != nil {
			t.Logf("Topics table query failed (table may not exist): %v", err)
		} else {
			t.Logf("Topics table has %d records", topicCount)
		}

		// 测试consumers表查询
		var consumerCount int
		err = conn.QueryRowCtx(context.Background(), &consumerCount, "SELECT COUNT(*) FROM consumers")
		if err != nil {
			t.Logf("Consumers table query failed (table may not exist): %v", err)
		} else {
			t.Logf("Consumers table has %d records", consumerCount)
		}

		// 测试messages表查询
		var messageCount int
		err = conn.QueryRowCtx(context.Background(), &messageCount, "SELECT COUNT(*) FROM messages")
		if err != nil {
			t.Logf("Messages table query failed (table may not exist): %v", err)
		} else {
			t.Logf("Messages table has %d records", messageCount)
		}
	})
}

// TestDatabaseTables 测试数据库表结构
func TestDatabaseTables(t *testing.T) {
	dataSource := "root:root123@tcp(localhost:3306)/message_center?charset=utf8mb4&parseTime=true&loc=Local"

	db, err := sql.Open("mysql", dataSource)
	if err != nil {
		t.Skipf("Database connection failed: %v. Skipping table tests.", err)
		return
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		t.Skipf("Database ping failed: %v. Skipping table tests.", err)
		return
	}

	expectedTables := []string{
		"topics",
		"consumers",
		"messages",
		"message_logs",
		"message_process_status",
		"delay_tasks",
		"cleanup_configs",
		"cleanup_stats",
	}

	for _, tableName := range expectedTables {
		t.Run("Table_"+tableName, func(t *testing.T) {
			var count int
			query := "SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = 'message_center' AND table_name = ?"
			err := db.QueryRow(query, tableName).Scan(&count)
			assert.NoError(t, err)
			assert.Equal(t, 1, count, "Table %s should exist", tableName)
		})
	}
}
