package admin

import (
	"context"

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
	// todo: add your logic here and delete this line

	return
}
