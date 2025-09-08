package admin

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type TriggerCleanupLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 手动触发清理
func NewTriggerCleanupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TriggerCleanupLogic {
	return &TriggerCleanupLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TriggerCleanupLogic) TriggerCleanup() (resp *types.CommonResponse, err error) {
	l.Logger.Info("TriggerCleanup called")

	// 检查清理服务是否可用
	if l.svcCtx.CleanupService == nil {
		l.Logger.Error("CleanupService is not initialized")
		return &types.CommonResponse{
			Code:    500,
			Message: "cleanup service is not available",
		}, nil
	}

	// 异步触发清理任务
	go func() {
		ctx := context.Background()
		result, err := l.svcCtx.CleanupService.TriggerManualCleanup(ctx, "all")
		if err != nil {
			l.Logger.Errorf("execute cleanup failed: %v", err)
		} else {
			l.Logger.Infof("cleanup task completed successfully: %+v", result)
		}
	}()

	l.Logger.Info("cleanup task triggered successfully")
	return &types.CommonResponse{
		Code:    200,
		Message: "cleanup task triggered successfully",
	}, nil
}
