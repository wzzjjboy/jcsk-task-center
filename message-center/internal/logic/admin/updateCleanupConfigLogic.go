package admin

import (
	"context"
	"fmt"

	"message-center/internal/service"
	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateCleanupConfigLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 更新清理配置
func NewUpdateCleanupConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCleanupConfigLogic {
	return &UpdateCleanupConfigLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateCleanupConfigLogic) UpdateCleanupConfig(req *types.CleanupConfigRequest) (resp *types.CommonResponse, err error) {
	l.Logger.Infof("UpdateCleanupConfig called with request: %+v", req)

	// 参数验证
	if req.DataType == "" {
		l.Logger.Error("data_type is required")
		return &types.CommonResponse{
			Code:    400,
			Message: "data_type is required",
		}, nil
	}

	if req.RetentionDays <= 0 {
		l.Logger.Error("retention_days must be greater than 0")
		return &types.CommonResponse{
			Code:    400,
			Message: "retention_days must be greater than 0",
		}, nil
	}

	// 检查清理服务是否可用
	if l.svcCtx.CleanupService == nil {
		l.Logger.Error("CleanupService is not initialized")
		return &types.CommonResponse{
			Code:    500,
			Message: "cleanup service is not available",
		}, nil
	}

	// 转换为服务层请求格式
	updateReq := &service.UpdateCleanupConfigRequest{
		DataType:      req.DataType,
		RetentionDays: req.RetentionDays,
		Enabled:       req.Enabled,
	}

	// 调用清理服务更新配置
	err = l.svcCtx.CleanupService.UpdateCleanupConfig(l.ctx, updateReq)
	if err != nil {
		l.Logger.Errorf("update cleanup config failed: %v", err)
		return &types.CommonResponse{
			Code:    500,
			Message: fmt.Sprintf("update cleanup config failed: %v", err),
		}, nil
	}

	l.Logger.Infof("cleanup config updated successfully: data_type=%s", req.DataType)
	return &types.CommonResponse{
		Code:    200,
		Message: "cleanup config updated successfully",
	}, nil
}
