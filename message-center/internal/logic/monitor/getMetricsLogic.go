package monitor

import (
	"context"

	"message-center/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetMetricsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 获取监控指标
func NewGetMetricsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetMetricsLogic {
	return &GetMetricsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetMetricsLogic) GetMetrics() (resp string, err error) {
	l.Info("GetMetrics called")

	// 调用监控服务获取真实的监控指标
	if l.svcCtx.MonitorService == nil {
		l.Logger.Error("MonitorService is not initialized")
		// 返回基础的系统信息
		resp = `# HELP message_center_info Information about the message center
# TYPE message_center_info gauge
message_center_info{version="1.0.0",build="dev",status="service_unavailable"} 1
`
		return resp, nil
	}

	// 获取Prometheus格式的监控指标
	resp = l.svcCtx.MonitorService.GetFullPrometheusMetrics(l.ctx)
	if resp == "" {
		// 如果监控服务返回空，提供基础指标
		resp = `# HELP message_center_info Information about the message center
# TYPE message_center_info gauge
message_center_info{version="1.0.0",build="dev",status="healthy"} 1
`
	}

	l.Info("metrics retrieved successfully")
	return resp, nil
}
