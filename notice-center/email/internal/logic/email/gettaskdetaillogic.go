package email

import (
	"context"

	"email-service/internal/svc"
	"email-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTaskDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查询任务详情
func NewGetTaskDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskDetailLogic {
	return &GetTaskDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetTaskDetailLogic) GetTaskDetail() (resp *types.TaskDetailResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
