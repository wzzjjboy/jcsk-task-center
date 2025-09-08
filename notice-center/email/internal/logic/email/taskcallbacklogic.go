package email

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"email-service/internal/svc"
	"email-service/internal/types"
	"email-service/shared/attachment"
	"email-service/shared/delaytask"
	"email-service/shared/errors"
	"email-service/shared/model"
	"email-service/shared/smtp"

	"github.com/zeromicro/go-zero/core/logx"
)

type TaskCallbackLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 延时任务回调
func NewTaskCallbackLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TaskCallbackLogic {
	return &TaskCallbackLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *TaskCallbackLogic) TaskCallback(req *types.CallbackRequest) (resp *types.CallbackResponse, err error) {
	l.Logger.Infof("Received callback for task: %s", req.TaskId)

	// 查询邮件任务
	emailTask, err := l.svcCtx.EmailTasksModel.FindOne(l.ctx, req.TaskId)
	if err != nil {
		l.Logger.Errorf("Failed to find email task %s: %v", req.TaskId, err)
		return nil, errors.ErrEmailTaskNotFound
	}

	// 检查任务状态
	if emailTask.Status != "pending" {
		l.Logger.Infof("Task %s is not in pending status: %s", req.TaskId, emailTask.Status)
		return &types.CallbackResponse{
			Success: true,
			Message: "Task already processed",
			TaskId:  req.TaskId,
		}, nil
	}

	// 解析延时任务数据
	emailData, err := delaytask.ParseEmailTaskData(req.Data)
	if err != nil {
		l.Logger.Errorf("Failed to parse email task data: %v", err)
		return nil, errors.ErrInvalidParams
	}

	// 更新任务状态为发送中
	err = l.svcCtx.EmailTasksModel.UpdateStatus(l.ctx, req.TaskId, "sending", sql.NullString{})
	if err != nil {
		l.Logger.Errorf("Failed to update task status: %v", err)
		return nil, errors.ErrInternalError
	}

	// 异步处理邮件发送
	go l.processEmailSending(emailTask, emailData)

	return &types.CallbackResponse{
		Success: true,
		Message: "Callback processed successfully",
		TaskId:  req.TaskId,
	}, nil
}

// processEmailSending 处理邮件发送
func (l *TaskCallbackLogic) processEmailSending(emailTask *model.EmailTasks, emailData *delaytask.EmailTaskData) {
	ctx := context.Background()

	// 选择可用的邮件账号
	account, err := l.selectAvailableAccount(emailData.Platform, emailData.To)
	if err != nil {
		l.Logger.Errorf("Failed to select account for task %s: %v", emailTask.Id, err)
		l.updateTaskStatus(ctx, emailTask.Id, "failed", err.Error())
		return
	}

	// 更新任务的账号信息
	emailTask.AccountId = sql.NullString{String: account.Id, Valid: true}
	emailTask.Platform = sql.NullString{String: account.Platform, Valid: true}

	// 解析附件
	var attachments []*attachment.ProcessedAttachment
	if emailTask.Attachments.Valid && emailTask.Attachments.String != "" {
		var attachmentConfigs []attachment.AttachmentConfig
		if err := json.Unmarshal([]byte(emailTask.Attachments.String), &attachmentConfigs); err == nil {
			processor := attachment.NewAttachmentProcessor()
			attachments, _ = processor.ProcessAttachments(attachmentConfigs)
		}
	}

	// 构建邮件消息
	message := &smtp.EmailMessage{
		To:          emailData.To,
		Cc:          emailData.Cc,
		Bcc:         emailData.Bcc,
		Subject:     emailData.Subject,
		Content:     emailData.Content,
		ContentType: emailData.ContentType,
		Attachments: attachments,
		Priority:    emailData.Priority,
	}

	// 创建SMTP发送器
	sender := smtp.NewSMTPSender(time.Duration(l.svcCtx.Config.Email.DefaultTimeout) * time.Second)

	// 发送邮件
	result := sender.SendEmail(account, message)

	if result.Success {
		// 发送成功
		l.Logger.Infof("Email sent successfully for task %s", emailTask.Id)
		l.updateTaskStatus(ctx, emailTask.Id, "sent", "")

		// 更新账号统计
		l.updateAccountStats(ctx, account.Id, true)
	} else {
		// 发送失败
		l.Logger.Errorf("Failed to send email for task %s: %s", emailTask.Id, result.ErrorMessage)

		// 检查是否需要重试
		if l.shouldRetry(emailTask, result.ErrorMessage) {
			l.retryEmailTask(ctx, emailTask)
		} else {
			l.updateTaskStatus(ctx, emailTask.Id, "failed", result.ErrorMessage)
		}

		// 更新账号统计
		l.updateAccountStats(ctx, account.Id, false)

		// 处理错误规则
		l.processErrorRules(ctx, account, result.ErrorMessage)
	}
}

// selectAvailableAccount 选择可用账号
func (l *TaskCallbackLogic) selectAvailableAccount(platform string, recipients []string) (*model.EmailAccounts, error) {
	// 优先从数据库查找可用账号
	// TODO: 实现从数据库查询账号的逻辑

	// 如果数据库中没有可用账号，使用配置文件中的默认账号
	defaultAccount := l.svcCtx.Config.Email.DefaultAccount
	if defaultAccount.Host != "" && defaultAccount.Username != "" {
		return &model.EmailAccounts{
			Id:        "config_default_account",
			Name:      defaultAccount.Name,
			Platform:  defaultAccount.Platform,
			Host:      defaultAccount.Host,
			Port:      int64(defaultAccount.Port),
			Username:  defaultAccount.Username,
			Password:  defaultAccount.Password,
			EnableSsl: defaultAccount.EnableSSL,
			Weight:    int64(defaultAccount.Weight),
			Status:    "active",
		}, nil
	}

	// 如果配置文件中也没有默认账号，返回错误
	return nil, errors.NewBusinessError(errors.ErrEmailAccountNotFound.Code, "No available email account found")
}

// updateTaskStatus 更新任务状态
func (l *TaskCallbackLogic) updateTaskStatus(ctx context.Context, taskId, status, errorMessage string) {
	var errMsg sql.NullString
	if errorMessage != "" {
		errMsg = sql.NullString{String: errorMessage, Valid: true}
	}

	if err := l.svcCtx.EmailTasksModel.UpdateStatus(ctx, taskId, status, errMsg); err != nil {
		l.Logger.Errorf("Failed to update task status: %v", err)
	}
}

// updateAccountStats 更新账号统计
func (l *TaskCallbackLogic) updateAccountStats(ctx context.Context, accountId string, success bool) {
	// 这里应该实现账号统计更新逻辑
	l.Logger.Infof("Updating account stats for %s, success: %v", accountId, success)
}

// shouldRetry 判断是否应该重试
func (l *TaskCallbackLogic) shouldRetry(emailTask *model.EmailTasks, errorMessage string) bool {
	// 检查重试次数
	if emailTask.RetryCount >= emailTask.MaxRetry {
		return false
	}

	// 检查错误类型，某些错误不应该重试
	sender := smtp.NewSMTPSender(30 * time.Second)
	_, _, permanent := sender.GetSMTPError(errors.NewBusinessError(0, errorMessage))

	return !permanent
}

// retryEmailTask 重试邮件任务
func (l *TaskCallbackLogic) retryEmailTask(ctx context.Context, emailTask *model.EmailTasks) {
	// 增加重试次数
	newRetryCount := emailTask.RetryCount + 1
	if err := l.svcCtx.EmailTasksModel.UpdateRetryCount(ctx, emailTask.Id, int(newRetryCount)); err != nil {
		l.Logger.Errorf("Failed to update retry count: %v", err)
		return
	}

	// 计算重试延时（指数退避）
	retryDelay := time.Duration(l.svcCtx.Config.Email.RetryInterval) * time.Second * time.Duration(newRetryCount)

	// 重新创建延时任务
	emailData := &delaytask.EmailTaskData{
		TaskID:      emailTask.Id,
		To:          []string{}, // 需要从数据库解析
		Subject:     emailTask.Subject,
		Content:     emailTask.Content,
		ContentType: emailTask.ContentType,
		Priority:    int(emailTask.Priority),
		CreatedAt:   emailTask.CreatedAt,
	}

	// 将EmailTaskData转换为map[string]interface{}
	emailDataMap := map[string]interface{}{
		"task_id":      fmt.Sprintf("%s_retry_%d", emailTask.Id, newRetryCount),
		"to":           emailData.To,
		"cc":           emailData.Cc,
		"bcc":          emailData.Bcc,
		"subject":      emailData.Subject,
		"content":      emailData.Content,
		"content_type": emailData.ContentType,
		"priority":     emailData.Priority,
		"platform":     emailData.Platform,
		"attachments":  []interface{}{}, // 重试时不包含附件
		"callback_url": fmt.Sprintf("http://%s:%d/api/v1/email/callback", l.svcCtx.Config.Host, l.svcCtx.Config.Port),
		"created_at":   emailData.CreatedAt,
	}

	// 使用消息中心发送重试任务
	scheduleAt := time.Now().Add(retryDelay)
	messageID, err := l.svcCtx.MessageCenterClient.SendEmailTask(ctx, emailDataMap, &scheduleAt, 3)
	if err != nil {
		l.Logger.Errorf("Failed to create retry task: %v", err)
		l.updateTaskStatus(ctx, emailTask.Id, "failed", "Failed to schedule retry")
	} else {
		l.Logger.Infof("Retry task scheduled with message ID: %s", messageID)
		l.updateTaskStatus(ctx, emailTask.Id, "pending", "Scheduled for retry")
	}
}

// processErrorRules 处理错误规则
func (l *TaskCallbackLogic) processErrorRules(ctx context.Context, account *model.EmailAccounts, errorMessage string) {
	// 这里应该实现错误规则处理逻辑
	l.Logger.Infof("Processing error rules for account %s, error: %s", account.Id, errorMessage)
}
