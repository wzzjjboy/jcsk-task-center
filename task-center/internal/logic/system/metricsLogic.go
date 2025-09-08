package system

import (
	"context"
	"runtime"
	"time"

	"task-center/internal/svc"
	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type MetricsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取系统监控指标
func NewMetricsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MetricsLogic {
	return &MetricsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MetricsLogic) Metrics() (resp *types.MetricsResponse, err error) {
	// 获取任务指标
	taskMetrics, err := l.getTaskMetrics()
	if err != nil {
		l.Errorf("Failed to get task metrics: %v", err)
		return nil, err
	}

	// 获取系统指标
	systemMetrics, err := l.getSystemMetrics()
	if err != nil {
		l.Errorf("Failed to get system metrics: %v", err)
		return nil, err
	}

	return &types.MetricsResponse{
		TaskMetrics:   *taskMetrics,
		SystemMetrics: *systemMetrics,
		Timestamp:     time.Now().Format(time.RFC3339),
	}, nil
}

// getTaskMetrics 获取任务指标
func (l *MetricsLogic) getTaskMetrics() (*types.TaskMetricsData, error) {
	// 获取任务统计
	stats, err := l.svcCtx.TaskService.GetTaskStats(l.ctx)
	if err != nil {
		return nil, err
	}

	// 计算成功率和失败率
	totalFinished := stats.Completed + stats.Failed
	var successRate, failureRate float64
	if totalFinished > 0 {
		successRate = float64(stats.Completed) / float64(totalFinished) * 100
		failureRate = float64(stats.Failed) / float64(totalFinished) * 100
	}

	// 获取平均执行时间（这里需要实现具体逻辑）
	avgDuration := 0.0 // 暂时设为0，需要从执行日志中计算

	return &types.TaskMetricsData{
		TotalTasks:     stats.Total,
		PendingTasks:   stats.Pending,
		RunningTasks:   stats.Running,
		CompletedTasks: stats.Completed,
		FailedTasks:    stats.Failed,
		CancelledTasks: stats.Cancelled,
		SuccessRate:    successRate,
		FailureRate:    failureRate,
		AvgDuration:    avgDuration,
	}, nil
}

// getSystemMetrics 获取系统指标
func (l *MetricsLogic) getSystemMetrics() (*types.SystemMetricsData, error) {
	// 获取内存统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// 获取Goroutine数量
	goroutineCount := int64(runtime.NumGoroutine())

	// 获取数据库连接状态
	dbStats := l.svcCtx.MySQL.GetDB().Stats()

	// 检查Redis连接状态
	redisConnected := true
	if err := l.svcCtx.Redis.GetClient().Ping(l.ctx).Err(); err != nil {
		redisConnected = false
	}

	return &types.SystemMetricsData{
		CpuUsage:       0, // CPU使用率需要额外实现
		MemoryUsage:    float64(m.Alloc),
		GoroutineCount: goroutineCount,
		DbConnActive:   int64(dbStats.InUse),
		DbConnIdle:     int64(dbStats.Idle),
		RedisConnected: redisConnected,
	}, nil
}
