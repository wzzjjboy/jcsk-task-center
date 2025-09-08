package task

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
	"task-center/internal/logic/task"
	"task-center/internal/svc"
)

// 取消指定的任务
func CancelTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := pathvar.Vars(r)
		taskID := vars["id"]

		l := task.NewCancelTaskLogic(r.Context(), svcCtx)
		resp, err := l.CancelTask(taskID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
