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
	// todo: add your logic here and delete this line

	return
}
