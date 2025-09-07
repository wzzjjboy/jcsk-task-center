package consumer

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateConsumerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新消费者
func NewUpdateConsumerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateConsumerLogic {
	return &UpdateConsumerLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateConsumerLogic) UpdateConsumer(req *types.UpdateConsumerRequest) (resp *types.ConsumerResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
