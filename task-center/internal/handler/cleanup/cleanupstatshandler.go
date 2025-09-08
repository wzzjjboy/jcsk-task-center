package cleanup

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"task-center/internal/logic/cleanup"
	"task-center/internal/svc"
)

// 获取数据清理统计信息
func CleanupStatsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := cleanup.NewCleanupStatsLogic(r.Context(), svcCtx)
		resp, err := l.CleanupStats()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
