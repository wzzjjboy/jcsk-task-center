package monitor

import (
	"net/http"

	"message-center/internal/logic/monitor"
	"message-center/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// 获取监控指标
func GetMetricsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := monitor.NewGetMetricsLogic(r.Context(), svcCtx)
		resp, err := l.GetMetrics()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			// 设置Prometheus指标的Content-Type
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(resp))
		}
	}
}
