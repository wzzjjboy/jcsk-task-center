package system

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"task-center/internal/logic/system"
	"task-center/internal/svc"
)

// 获取系统监控指标
func MetricsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := system.NewMetricsLogic(r.Context(), svcCtx)
		resp, err := l.Metrics()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
