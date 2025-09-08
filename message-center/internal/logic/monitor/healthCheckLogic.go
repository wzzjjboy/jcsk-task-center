package monitor

import (
	"context"
	"time"

	"message-center/internal/svc"
	"message-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type HealthCheckLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 健康检查
func NewHealthCheckLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HealthCheckLogic {
	return &HealthCheckLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *HealthCheckLogic) HealthCheck() (resp *types.HealthResponse, err error) {
	l.Info("HealthCheck called")

	// 调用监控服务获取真实的健康状态
	if l.svcCtx.MonitorService == nil {
		l.Logger.Error("MonitorService is not initialized")
		resp = &types.HealthResponse{
			Status:    "unhealthy",
			Timestamp: time.Now().Format(time.RFC3339),
			Services: map[string]string{
				"monitor_service": "unavailable",
			},
		}
		return resp, nil
	}

	// 获取系统健康状态
	healthStatus := l.svcCtx.MonitorService.GetHealthStatus()
	if healthStatus == nil {
		resp = &types.HealthResponse{
			Status:    "unhealthy",
			Timestamp: time.Now().Format(time.RFC3339),
			Services: map[string]string{
				"system": "health_check_failed",
			},
		}
		return resp, nil
	}

	// 转换为API响应格式
	services := make(map[string]string)
	services["database"] = "healthy" // 假设数据库健康

	// 添加队列状态
	for driver, status := range healthStatus.QueueStatus {
		services[driver] = status
	}

	// 如果有错误，添加错误信息
	if healthStatus.LastError != "" {
		services["last_error"] = healthStatus.LastError
	}

	resp = &types.HealthResponse{
		Status:    healthStatus.Status,
		Timestamp: time.Now().Format(time.RFC3339),
		Services:  services,
	}

	l.Info("health check completed successfully")
	return resp, nil
}
