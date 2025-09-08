package delaytask

import (
	"email-service/shared/config"
)

// ServiceType 服务类型
type ServiceType string

const (
	ServiceTypeHTTP ServiceType = "http"
	ServiceTypeMock ServiceType = "mock"
)

// NewDelayTaskService 创建延时任务服务
func NewDelayTaskService(serviceType ServiceType, cfg config.DelayTaskConfig) DelayTaskService {
	switch serviceType {
	case ServiceTypeMock:
		return NewMockDelayTaskService()
	case ServiceTypeHTTP:
		fallthrough
	default:
		return NewDelayTaskClient(cfg)
	}
}

// MustNewDelayTaskService 创建延时任务服务，失败时panic
func MustNewDelayTaskService(serviceType ServiceType, cfg config.DelayTaskConfig) DelayTaskService {
	service := NewDelayTaskService(serviceType, cfg)
	if service == nil {
		panic("failed to create delay task service")
	}
	return service
}
