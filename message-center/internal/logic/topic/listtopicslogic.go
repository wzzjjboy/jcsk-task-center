package topic

import (
	"context"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTopicsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取Topic列表
func NewListTopicsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTopicsLogic {
	return &ListTopicsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListTopicsLogic) ListTopics(req *types.PageRequest) (resp *types.ListTopicsResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
