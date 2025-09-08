package task

import (
	"encoding/json"
	"net/http"

	"task-center/internal/logic/task"
	"task-center/internal/middleware"
	"task-center/internal/svc"
	"task-center/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// 创建新的回调任务
func CreateTaskHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logx.Infof("CreateTaskHandler called: %s %s", r.Method, r.URL.Path)

		var req types.CreateTaskRequest

		// 手动解析JSON，绕过内置验证
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logx.Errorf("JSON decode error: %v", err)
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		logx.Infof("Request decoded: %+v", req)

		// 在Handler层进行验证，以便返回正确的错误格式
		mode := svcCtx.Config.Mode
		if mode == "" {
			mode = "prod" // 默认生产模式
		}

		// 添加调试日志
		logx.Infof("CreateTaskHandler: mode=%s, callback_url=%s", mode, req.CallbackUrl)

		validator := middleware.NewTaskValidationRulesWithMode(mode)
		if validationErrors := validator.ValidateCreateTaskRequest(&req); len(validationErrors) > 0 {
			logx.Errorf("Validation failed in handler: mode=%s, errors=%+v", mode, validationErrors)
			middleware.WriteValidationErrorResponse(w, r, validationErrors)
			return
		}

		logx.Infof("Validation passed, calling logic")

		l := task.NewCreateTaskLogic(r.Context(), svcCtx)
		resp, err := l.CreateTask(&req)
		if err != nil {
			logx.Errorf("Logic error: %v", err)
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			logx.Infof("Logic success: %+v", resp)
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
