package task

import (
	"net/http"

	"task-center/internal/logic/task"
	"task-center/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
	"github.com/zeromicro/go-zero/rest/pathvar"
)

// 根据任务ID查询任务详情
func GetTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 获取路径参数
		vars := pathvar.Vars(r)
		taskID := vars["id"]

		l := task.NewGetTaskLogic(r.Context(), svcCtx, taskID)
		resp, err := l.GetTask()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
