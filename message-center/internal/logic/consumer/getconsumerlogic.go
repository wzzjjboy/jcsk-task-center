package consumer

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConsumerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取消费者详情
func NewGetConsumerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConsumerLogic {
	return &GetConsumerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetConsumerLogic) GetConsumer() (resp *types.ConsumerResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
