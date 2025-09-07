package consumer

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UnregisterConsumerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 注销消费者
func NewUnregisterConsumerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnregisterConsumerLogic {
	return &UnregisterConsumerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UnregisterConsumerLogic) UnregisterConsumer() (resp *types.CommonResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
