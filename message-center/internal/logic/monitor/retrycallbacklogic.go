package monitor

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RetryCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 重试回调接口
func NewRetryCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetryCallbackLogic {
	return &RetryCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RetryCallbackLogic) RetryCallback(req *types.RetryCallbackRequest) (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
