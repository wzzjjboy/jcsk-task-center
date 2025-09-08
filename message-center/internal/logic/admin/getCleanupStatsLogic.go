package admin

import (
	"context"
	"time"

	"message-center/internal/service"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCleanupStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取清理统计
func NewGetCleanupStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCleanupStatsLogic {
	return &GetCleanupStatsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCleanupStatsLogic) GetCleanupStats() (resp *types.ListCleanupStatsResponse, err error) {
	l.Logger.Info("GetCleanupStats called")

	// 检查清理服务是否可用
	if l.svcCtx.CleanupService == nil {
		l.Logger.Error("CleanupService is not initialized")
		return &types.ListCleanupStatsResponse{
			Items: []types.CleanupStatsResponse{},
		}, nil
	}

	// 构建查询请求（获取最近7天的统计）
	req := &service.CleanupStatsRequest{
		Days: 7,
	}

	// 获取清理统计
	stats, err := l.svcCtx.CleanupService.GetCleanupStatistics(l.ctx, req)
	if err != nil {
		l.Logger.Errorf("get cleanup statistics failed: %v", err)
		return &types.ListCleanupStatsResponse{
			Items: []types.CleanupStatsResponse{},
		}, nil
	}

	// 转换为API响应格式
	items := make([]types.CleanupStatsResponse, 0, len(stats.Statistics))
	for _, stat := range stats.Statistics {
		// 解析Duration字符串并转换为毫秒
		durationMs := 0
		if duration, err := time.ParseDuration(stat.Duration); err == nil {
			durationMs = int(duration.Nanoseconds() / 1000000)
		}

		item := types.CleanupStatsResponse{
			Id:           stat.ID,
			DataType:     stat.DataType,
			DeletedCount: stat.DeletedCount,
			Duration:     durationMs,
			Success:      stat.Success,
			ErrorMessage: stat.ErrorMessage,
			StartTime:    stat.StartTime.Format(time.RFC3339),
			EndTime:      stat.EndTime.Format(time.RFC3339),
		}
		items = append(items, item)
	}

	l.Logger.Infof("cleanup statistics retrieved successfully: count=%d", len(items))
	return &types.ListCleanupStatsResponse{
		Items: items,
	}, nil
}
