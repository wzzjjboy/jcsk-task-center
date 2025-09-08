package account

import (
	"context"

	"email-service/internal/svc"
	"email-service/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type SelectAccountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 选择可用账号
func NewSelectAccountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SelectAccountLogic {
	return &SelectAccountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SelectAccountLogic) SelectAccount(req *types.SelectAccountRequest) (resp *types.SelectAccountResponse, err error) {
	// todo: add your logic here and delete this line

	return
}
