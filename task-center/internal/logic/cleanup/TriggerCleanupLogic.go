package cleanup

import (
	"context"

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
	// todo: add your logic here and delete this line

	return
}
