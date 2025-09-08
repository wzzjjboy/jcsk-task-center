package cleanup

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"task-center/internal/logic/cleanup"
	"task-center/internal/svc"
	"task-center/internal/types"
)

// 手动触发数据清理
func TriggerCleanupHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.TriggerCleanupRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := cleanup.NewTriggerCleanupLogic(r.Context(), svcCtx)
		resp, err := l.TriggerCleanup(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
