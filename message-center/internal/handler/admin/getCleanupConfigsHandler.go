package admin

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"message-center/internal/logic/admin"
	"message-center/internal/svc"
)

// 获取清理配置
func GetCleanupConfigsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := admin.NewGetCleanupConfigsLogic(r.Context(), svcCtx)
		resp, err := l.GetCleanupConfigs()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
