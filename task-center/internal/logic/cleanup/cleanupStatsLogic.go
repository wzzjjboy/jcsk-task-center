package cleanup

import (
	"context"

	"task-center/internal/svc"
	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CleanupStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取数据清理统计信息
func NewCleanupStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CleanupStatsLogic {
	return &CleanupStatsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CleanupStatsLogic) CleanupStats() (resp *types.CleanupStatsResponse, err error) {
	stats, err := l.svcCtx.CleanupService.GetCleanupStats(l.ctx)
	if err != nil {
		l.Errorf("Failed to get cleanup stats: %v", err)
		return nil, err
	}

	// 转换为响应类型
	var cleanupResults []types.CleanupResult
	for _, result := range stats.CleanupResults {
		cleanupResults = append(cleanupResults, types.CleanupResult{
			DeletedCount:  result.DeletedCount,
			StartTime:     result.StartTime.Unix(),
			EndTime:       result.EndTime.Unix(),
			Duration:      int64(result.Duration.Milliseconds()),
			Error:         result.Error,
			TableName:     result.TableName,
			RetentionDays: result.RetentionDays,
		})
	}

	return &types.CleanupStatsResponse{
		LastCleanupTime:   stats.LastCleanupTime.Unix(),
		TotalCleanupCount: stats.TotalCleanupCount,
		CleanupResults:    cleanupResults,
		NextScheduledTime: stats.NextScheduledTime.Unix(),
		CleanupStatus:     stats.CleanupStatus,
		RetentionPolicies: stats.RetentionPolicies,
	}, nil
}
