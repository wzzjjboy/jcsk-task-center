package admin

import (
	"context"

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
	// todo: add your logic here and delete this line

	return
}
