package account

import (
	"net/http"

	"email-service/internal/logic/account"
	"email-service/internal/svc"
	"email-service/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 选择可用账号
func SelectAccountHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.SelectAccountRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := account.NewSelectAccountLogic(r.Context(), svcCtx)
		resp, err := l.SelectAccount(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
