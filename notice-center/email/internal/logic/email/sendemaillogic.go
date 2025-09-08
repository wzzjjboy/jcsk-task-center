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
	"email-service/shared/email"
	"email-service/shared/errors"
	"email-service/shared/model"
	"email-service/shared/template"
	"email-service/shared/utils"

	"github.com/zeromicro/go-zero/core/logx"
)

type SendEmailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发送邮件
func NewSendEmailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendEmailLogic {
	return &SendEmailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SendEmailLogic) SendEmail(req *types.SendEmailRequest) (resp *types.SendEmailResponse, err error) {
	// 生成任务ID
	taskId := utils.GenerateID("email")

	// 转换请求为邮件处理器格式
	emailReq := &email.EmailRequest{
		To:          req.To,
		Cc:          req.Cc,
		Bcc:         req.Bcc,
		Subject:     req.Subject,
		Content:     req.Content,
		ContentType: req.ContentType,
		Priority:    req.Priority,
		Platform:    req.Platform,
	}

	// 转换模板配置
	if req.Template != nil {
		emailReq.Template = &template.TemplateConfig{
			TemplateID: req.Template.TemplateId,
			Variables:  req.Template.Variables,
		}
	}

	// 转换附件配置
	if len(req.Attachments) > 0 {
		emailReq.Attachments = make([]attachment.AttachmentConfig, len(req.Attachments))
		for i, att := range req.Attachments {
			emailReq.Attachments[i] = attachment.AttachmentConfig{
				FileName:    att.FileName,
				ContentType: att.ContentType,
				Content:     att.Content,
				Size:        att.Size,
			}
		}
	}

	// 处理邮件内容
	processedEmail, err := l.svcCtx.EmailProcessor.ProcessEmail(emailReq)
	if err != nil {
		l.Logger.Errorf("Failed to process email: %v", err)
		return nil, err
	}

	// 序列化邮件数据
	toJson, _ := json.Marshal(processedEmail.To)
	ccJson, _ := json.Marshal(processedEmail.Cc)
	bccJson, _ := json.Marshal(processedEmail.Bcc)
	templateJson, _ := json.Marshal(req.Template)
	attachmentsJson, _ := json.Marshal(req.Attachments)

	// 解析延时时间
	var delayTime sql.NullTime
	if req.DelayTime != "" {
		if parsedTime, parseErr := utils.ParseTimeString(req.DelayTime); parseErr == nil {
			delayTime = sql.NullTime{Time: parsedTime, Valid: true}
		}
	}

	// 创建邮件任务记录
	emailTask := &model.EmailTasks{
		Id:             taskId,
		ToAddresses:    string(toJson),
		CcAddresses:    sql.NullString{String: string(ccJson), Valid: len(processedEmail.Cc) > 0},
		BccAddresses:   sql.NullString{String: string(bccJson), Valid: len(processedEmail.Bcc) > 0},
		Subject:        processedEmail.Subject,
		Content:        processedEmail.Content,
		ContentType:    processedEmail.ContentType,
		TemplateConfig: sql.NullString{String: string(templateJson), Valid: req.Template != nil},
		Attachments:    sql.NullString{String: string(attachmentsJson), Valid: len(req.Attachments) > 0},
		Priority:       int64(processedEmail.Priority),
		Status:         "pending",
		Platform:       sql.NullString{String: processedEmail.Platform, Valid: processedEmail.Platform != ""},
		DelayTime:      delayTime,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	// 保存到数据库
	_, err = l.svcCtx.EmailTasksModel.Insert(l.ctx, emailTask)
	if err != nil {
		l.Logger.Errorf("Failed to insert email task: %v", err)
		return nil, errors.ErrInternalError
	}

	// 准备发送到消息中心的数据
	var scheduleAt *time.Time
	if delayTime.Valid {
		scheduleAt = &delayTime.Time
	}

	// 构建邮件任务数据
	emailTaskData := map[string]interface{}{
		"task_id":      taskId,
		"to":           processedEmail.To,
		"cc":           processedEmail.Cc,
		"bcc":          processedEmail.Bcc,
		"subject":      processedEmail.Subject,
		"content":      processedEmail.Content,
		"content_type": processedEmail.ContentType,
		"priority":     processedEmail.Priority,
		"platform":     processedEmail.Platform,
		"attachments":  processedEmail.Attachments,
		"callback_url": fmt.Sprintf("http://%s:%d/api/v1/email/callback", l.svcCtx.Config.Host, l.svcCtx.Config.Port),
		"created_at":   time.Now(),
	}

	// 发送任务到消息中心
	messageTaskID, err := l.svcCtx.MessageCenterClient.SendEmailTask(l.ctx, emailTaskData, scheduleAt, processedEmail.Priority)
	if err != nil {
		l.Logger.Errorf("Failed to send task to message center: %v", err)
		// 更新任务状态为失败
		l.svcCtx.EmailTasksModel.UpdateStatus(l.ctx, taskId, "failed", sql.NullString{String: err.Error(), Valid: true})
		return nil, errors.ErrInternalError
	}

	// TODO: 将来可以在数据库中添加message_task_id字段来保存消息中心任务ID
	l.Logger.Infof("Message center task ID: %s for email task: %s", messageTaskID, taskId)

	l.Logger.Infof("Email task created successfully: %s", taskId)

	return &types.SendEmailResponse{
		TaskId:  taskId,
		Status:  "pending",
		Message: "Email task created successfully",
	}, nil
}
