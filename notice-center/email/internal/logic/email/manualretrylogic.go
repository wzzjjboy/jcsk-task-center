package email

import (
	"context"

	"email-service/internal/svc"
	"email-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ManualRetryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 手动重试任务
func NewManualRetryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ManualRetryLogic {
	return &ManualRetryLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ManualRetryLogic) ManualRetry(req *types.ManualRetryRequest) (resp *types.ManualRetryResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
