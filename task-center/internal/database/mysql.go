package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"task-center/internal/config"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/mattn/go-sqlite3"
	"github.com/zeromicro/go-zero/core/logx"
)

// MySQLConnection MySQL连接管理器
type MySQLConnection struct {
	db     *sql.DB
	config config.DatabaseConfig
}

// NewMySQLConnection 创建MySQL连接
func NewMySQLConnection(cfg config.DatabaseConfig) (*MySQLConnection, error) {
	db, err := sql.Open(cfg.Driver, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// 配置连接池
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// 测试连接
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	logx.Infof("MySQL connection established successfully")
	return &MySQLConnection{
		db:     db,
		config: cfg,
	}, nil
}

// GetDB 获取数据库连接
func (m *MySQLConnection) GetDB() *sql.DB {
	return m.db
}

// Close 关闭数据库连接
func (m *MySQLConnection) Close() error {
	if m.db != nil {
		logx.Info("Closing MySQL connection")
		return m.db.Close()
	}
	return nil
}

// Ping 检查数据库连接状态
func (m *MySQLConnection) Ping() error {
	return m.db.Ping()
}

// Stats 获取连接池统计信息
func (m *MySQLConnection) Stats() sql.DBStats {
	return m.db.Stats()
}

// IsHealthy 检查数据库是否健康
func (m *MySQLConnection) IsHealthy() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := m.db.PingContext(ctx); err != nil {
		logx.Errorf("Database health check failed: %v", err)
		return false
	}

	// 检查连接池状态
	stats := m.Stats()
	if stats.OpenConnections == 0 {
		logx.Error("No open database connections")
		return false
	}

	return true
}

// ExecuteInTransaction 在事务中执行操作
func (m *MySQLConnection) ExecuteInTransaction(fn func(*sql.Tx) error) error {
	tx, err := m.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			logx.Errorf("Failed to rollback transaction: %v", rbErr)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetConnectionInfo 获取连接信息
func (m *MySQLConnection) GetConnectionInfo() map[string]interface{} {
	stats := m.Stats()
	return map[string]interface{}{
		"driver":              m.config.Driver,
		"max_open_conns":      m.config.MaxOpenConns,
		"max_idle_conns":      m.config.MaxIdleConns,
		"open_connections":    stats.OpenConnections,
		"in_use":              stats.InUse,
		"idle":                stats.Idle,
		"wait_count":          stats.WaitCount,
		"wait_duration":       stats.WaitDuration.String(),
		"max_idle_closed":     stats.MaxIdleClosed,
		"max_lifetime_closed": stats.MaxLifetimeClosed,
	}
}
