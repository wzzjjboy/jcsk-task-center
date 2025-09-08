package admin

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"message-center/internal/logic/admin"
	"message-center/internal/svc"
	"message-center/internal/types"
)

// 更新清理配置
func UpdateCleanupConfigHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CleanupConfigRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := admin.NewUpdateCleanupConfigLogic(r.Context(), svcCtx)
		resp, err := l.UpdateCleanupConfig(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
