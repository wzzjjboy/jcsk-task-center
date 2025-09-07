package monitor

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"
	"message-center/internal/svc"
)

type GetMetricsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取监控指标
func NewGetMetricsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMetricsLogic {
	return &GetMetricsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMetricsLogic) GetMetrics() (resp string, err error) {
	// todo: add your logic here and delete this line

	return
}
