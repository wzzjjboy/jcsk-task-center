package email

import (
	"net/http"

	"email-service/internal/logic/email"
	"email-service/internal/svc"
	"email-service/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 手动重试任务
func ManualRetryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ManualRetryRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := email.NewManualRetryLogic(r.Context(), svcCtx)
		resp, err := l.ManualRetry(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
