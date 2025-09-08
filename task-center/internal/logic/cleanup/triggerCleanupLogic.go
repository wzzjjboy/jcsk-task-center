package cleanup

import (
	"context"
	"fmt"
	"time"

	"task-center/internal/cleanup"
	"task-center/internal/model"
	"task-center/internal/svc"
	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TriggerCleanupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 手动触发数据清理
func NewTriggerCleanupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TriggerCleanupLogic {
	return &TriggerCleanupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TriggerCleanupLogic) TriggerCleanup(req *types.TriggerCleanupRequest) (resp *types.TriggerCleanupResponse, err error) {
	l.Infof("Triggering manual cleanup: type=%s, retention_days=%d", req.CleanupType, req.RetentionDays)

	var results []types.CleanupResult
	startTime := time.Now()

	switch req.CleanupType {
	case "execution_logs":
		result, err := l.svcCtx.CleanupService.CleanupExecutionLogs(l.ctx, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup execution logs: %v", err)
			return nil, fmt.Errorf("failed to cleanup execution logs: %w", err)
		}
		results = append(results, l.convertCleanupResult(result))

	case "completed_tasks":
		result, err := l.svcCtx.CleanupService.CleanupTasks(l.ctx, model.TaskStatusCompleted, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup completed tasks: %v", err)
			return nil, fmt.Errorf("failed to cleanup completed tasks: %w", err)
		}
		results = append(results, l.convertCleanupResult(result))

	case "cancelled_tasks":
		result, err := l.svcCtx.CleanupService.CleanupTasks(l.ctx, model.TaskStatusCancelled, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup cancelled tasks: %v", err)
			return nil, fmt.Errorf("failed to cleanup cancelled tasks: %w", err)
		}
		results = append(results, l.convertCleanupResult(result))

	case "task_metrics":
		result, err := l.svcCtx.CleanupService.CleanupTaskMetrics(l.ctx, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup task metrics: %v", err)
			return nil, fmt.Errorf("failed to cleanup task metrics: %w", err)
		}
		results = append(results, l.convertCleanupResult(result))

	case "callback_metrics":
		result, err := l.svcCtx.CleanupService.CleanupCallbackMetrics(l.ctx, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup callback metrics: %v", err)
			return nil, fmt.Errorf("failed to cleanup callback metrics: %w", err)
		}
		results = append(results, l.convertCleanupResult(result))

	case "all":
		// 清理所有类型的数据
		logResult, err := l.svcCtx.CleanupService.CleanupExecutionLogs(l.ctx, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup execution logs: %v", err)
		} else {
			results = append(results, l.convertCleanupResult(logResult))
		}

		completedResult, err := l.svcCtx.CleanupService.CleanupTasks(l.ctx, model.TaskStatusCompleted, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup completed tasks: %v", err)
		} else {
			results = append(results, l.convertCleanupResult(completedResult))
		}

		cancelledResult, err := l.svcCtx.CleanupService.CleanupTasks(l.ctx, model.TaskStatusCancelled, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup cancelled tasks: %v", err)
		} else {
			results = append(results, l.convertCleanupResult(cancelledResult))
		}

		taskMetricResult, err := l.svcCtx.CleanupService.CleanupTaskMetrics(l.ctx, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup task metrics: %v", err)
		} else {
			results = append(results, l.convertCleanupResult(taskMetricResult))
		}

		callbackMetricResult, err := l.svcCtx.CleanupService.CleanupCallbackMetrics(l.ctx, req.RetentionDays)
		if err != nil {
			l.Errorf("Failed to cleanup callback metrics: %v", err)
		} else {
			results = append(results, l.convertCleanupResult(callbackMetricResult))
		}

	default:
		return nil, fmt.Errorf("unsupported cleanup type: %s", req.CleanupType)
	}

	duration := time.Since(startTime)
	var totalDeleted int64
	for _, result := range results {
		totalDeleted += result.DeletedCount
	}

	l.Infof("Manual cleanup completed in %v, total deleted: %d records", duration, totalDeleted)

	return &types.TriggerCleanupResponse{
		Success:       true,
		Message:       fmt.Sprintf("Cleanup completed successfully, deleted %d records", totalDeleted),
		TotalDeleted:  totalDeleted,
		Duration:      int64(duration.Milliseconds()),
		CleanupType:   req.CleanupType,
		RetentionDays: req.RetentionDays,
		Results:       results,
	}, nil
}

func (l *TriggerCleanupLogic) convertCleanupResult(result *cleanup.CleanupResult) types.CleanupResult {
	return types.CleanupResult{
		DeletedCount:  result.DeletedCount,
		StartTime:     result.StartTime.Unix(),
		EndTime:       result.EndTime.Unix(),
		Duration:      int64(result.Duration.Milliseconds()),
		Error:         result.Error,
		TableName:     result.TableName,
		RetentionDays: result.RetentionDays,
	}
}
