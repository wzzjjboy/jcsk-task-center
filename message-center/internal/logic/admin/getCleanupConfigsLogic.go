package admin

import (
	"context"
	"time"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCleanupConfigsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取清理配置
func NewGetCleanupConfigsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCleanupConfigsLogic {
	return &GetCleanupConfigsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetCleanupConfigsLogic) GetCleanupConfigs() (resp *types.ListCleanupConfigsResponse, err error) {
	l.Info("GetCleanupConfigs called")

	// 检查清理服务是否可用
	if l.svcCtx.CleanupService == nil {
		l.Logger.Error("CleanupService is not initialized")
		return &types.ListCleanupConfigsResponse{
			Items: []types.CleanupConfigResponse{},
		}, nil
	}

	// 获取清理配置
	configs, err := l.svcCtx.CleanupService.GetCleanupConfigs(l.ctx)
	if err != nil {
		l.Logger.Errorf("get cleanup configs failed: %v", err)
		return &types.ListCleanupConfigsResponse{
			Items: []types.CleanupConfigResponse{},
		}, nil
	}

	// 转换为API响应格式
	items := make([]types.CleanupConfigResponse, 0, len(configs))
	for _, config := range configs {
		item := types.CleanupConfigResponse{
			Id:            config.ID,
			DataType:      config.DataType,
			RetentionDays: config.RetentionDays,
			Enabled:       config.Enabled,
			LastCleanupAt: config.LastCleanupAt.Format(time.RFC3339),
			CreatedAt:     config.CreatedAt.Format(time.RFC3339),
			UpdatedAt:     config.UpdatedAt.Format(time.RFC3339),
		}
		items = append(items, item)
	}

	l.Logger.Infof("cleanup configs retrieved successfully: count=%d", len(items))
	return &types.ListCleanupConfigsResponse{
		Items: items,
	}, nil
}
