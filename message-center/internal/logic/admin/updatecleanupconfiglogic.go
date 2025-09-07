package admin

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCleanupConfigLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新清理配置
func NewUpdateCleanupConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCleanupConfigLogic {
	return &UpdateCleanupConfigLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCleanupConfigLogic) UpdateCleanupConfig(req *types.CleanupConfigRequest) (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
