package model

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var _ EmailTasksModel = (*customEmailTasksModel)(nil)

type (
	// EmailTasksModel is an interface to be customized, add more methods here,
	// and implement the added methods in customEmailTasksModel.
	EmailTasksModel interface {
		emailTasksModel
		withSession(session sqlx.Session) EmailTasksModel
		// 自定义查询方法
		FindByStatus(ctx context.Context, status string, limit int) ([]*EmailTasks, error)
		FindPendingTasks(ctx context.Context, limit int) ([]*EmailTasks, error)
		FindDelayedTasks(ctx context.Context, beforeTime time.Time, limit int) ([]*EmailTasks, error)
		UpdateStatus(ctx context.Context, id string, status string, errorMessage sql.NullString) error
		UpdateRetryCount(ctx context.Context, id string, retryCount int) error
		CountByStatus(ctx context.Context, status string) (int64, error)
		FindTasksByAccountId(ctx context.Context, accountId string, limit int) ([]*EmailTasks, error)
		FindTasksByPlatform(ctx context.Context, platform string, limit int) ([]*EmailTasks, error)
		FindTasksInTimeRange(ctx context.Context, startTime, endTime time.Time, limit int) ([]*EmailTasks, error)
	}

	customEmailTasksModel struct {
		*defaultEmailTasksModel
	}
)

// NewEmailTasksModel returns a model for the database table.
func NewEmailTasksModel(conn sqlx.SqlConn) EmailTasksModel {
	return &customEmailTasksModel{
		defaultEmailTasksModel: newEmailTasksModel(conn),
	}
}

func (m *customEmailTasksModel) withSession(session sqlx.Session) EmailTasksModel {
	return NewEmailTasksModel(sqlx.NewSqlConnFromSession(session))
}

// FindByStatus 根据状态查询任务
func (m *customEmailTasksModel) FindByStatus(ctx context.Context, status string, limit int) ([]*EmailTasks, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE status = ? ORDER BY created_at DESC LIMIT ?", emailTasksRows, m.table)
	var resp []*EmailTasks
	err := m.conn.QueryRowsCtx(ctx, &resp, query, status, limit)
	return resp, err
}

// FindPendingTasks 查询待处理任务
func (m *customEmailTasksModel) FindPendingTasks(ctx context.Context, limit int) ([]*EmailTasks, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE status = 'pending' AND (delay_time IS NULL OR delay_time <= NOW()) ORDER BY priority DESC, created_at ASC LIMIT ?", emailTasksRows, m.table)
	var resp []*EmailTasks
	err := m.conn.QueryRowsCtx(ctx, &resp, query, limit)
	return resp, err
}

// FindDelayedTasks 查询延时任务
func (m *customEmailTasksModel) FindDelayedTasks(ctx context.Context, beforeTime time.Time, limit int) ([]*EmailTasks, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE status = 'pending' AND delay_time IS NOT NULL AND delay_time <= ? ORDER BY delay_time ASC LIMIT ?", emailTasksRows, m.table)
	var resp []*EmailTasks
	err := m.conn.QueryRowsCtx(ctx, &resp, query, beforeTime, limit)
	return resp, err
}

// UpdateStatus 更新任务状态
func (m *customEmailTasksModel) UpdateStatus(ctx context.Context, id string, status string, errorMessage sql.NullString) error {
	query := fmt.Sprintf("UPDATE %s SET status = ?, error_message = ?, updated_at = NOW() WHERE id = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, status, errorMessage, id)
	return err
}

// UpdateRetryCount 更新重试次数
func (m *customEmailTasksModel) UpdateRetryCount(ctx context.Context, id string, retryCount int) error {
	query := fmt.Sprintf("UPDATE %s SET retry_count = ?, updated_at = NOW() WHERE id = ?", m.table)
	_, err := m.conn.ExecCtx(ctx, query, retryCount, id)
	return err
}

// CountByStatus 统计指定状态的任务数量
func (m *customEmailTasksModel) CountByStatus(ctx context.Context, status string) (int64, error) {
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE status = ?", m.table)
	var count int64
	err := m.conn.QueryRowCtx(ctx, &count, query, status)
	return count, err
}

// FindTasksByAccountId 根据账号ID查询任务
func (m *customEmailTasksModel) FindTasksByAccountId(ctx context.Context, accountId string, limit int) ([]*EmailTasks, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE account_id = ? ORDER BY created_at DESC LIMIT ?", emailTasksRows, m.table)
	var resp []*EmailTasks
	err := m.conn.QueryRowsCtx(ctx, &resp, query, accountId, limit)
	return resp, err
}

// FindTasksByPlatform 根据平台查询任务
func (m *customEmailTasksModel) FindTasksByPlatform(ctx context.Context, platform string, limit int) ([]*EmailTasks, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE platform = ? ORDER BY created_at DESC LIMIT ?", emailTasksRows, m.table)
	var resp []*EmailTasks
	err := m.conn.QueryRowsCtx(ctx, &resp, query, platform, limit)
	return resp, err
}

// FindTasksInTimeRange 查询时间范围内的任务
func (m *customEmailTasksModel) FindTasksInTimeRange(ctx context.Context, startTime, endTime time.Time, limit int) ([]*EmailTasks, error) {
	query := fmt.Sprintf("SELECT %s FROM %s WHERE created_at BETWEEN ? AND ? ORDER BY created_at DESC LIMIT ?", emailTasksRows, m.table)
	var resp []*EmailTasks
	err := m.conn.QueryRowsCtx(ctx, &resp, query, startTime, endTime, limit)
	return resp, err
}
