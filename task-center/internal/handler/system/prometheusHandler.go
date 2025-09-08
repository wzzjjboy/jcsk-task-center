package system

import (
	"net/http"

	"task-center/internal/svc"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// PrometheusHandler Prometheus指标处理器
func PrometheusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	// 如果ServiceContext中有PrometheusCollector，使用它的注册器
	if svcCtx.PrometheusCollector != nil {
		handler := promhttp.HandlerFor(svcCtx.PrometheusCollector.GetRegistry(), promhttp.HandlerOpts{})
		return func(w http.ResponseWriter, r *http.Request) {
			handler.ServeHTTP(w, r)
		}
	}

	// 否则使用默认的Prometheus处理器
	handler := promhttp.Handler()
	return func(w http.ResponseWriter, r *http.Request) {
		handler.ServeHTTP(w, r)
	}
}
