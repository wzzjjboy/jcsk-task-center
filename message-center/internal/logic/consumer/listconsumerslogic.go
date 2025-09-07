package consumer

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListConsumersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取消费者列表
func NewListConsumersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListConsumersLogic {
	return &ListConsumersLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListConsumersLogic) ListConsumers(req *types.PageRequest) (resp *types.ListConsumersResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
