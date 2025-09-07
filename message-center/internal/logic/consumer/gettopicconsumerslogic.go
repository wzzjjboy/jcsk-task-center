package consumer

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTopicConsumersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取Topic的消费者列表
func NewGetTopicConsumersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTopicConsumersLogic {
	return &GetTopicConsumersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTopicConsumersLogic) GetTopicConsumers(req *types.PageRequest) (resp *types.ListConsumersResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
