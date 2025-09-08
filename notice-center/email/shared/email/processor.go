package email

import (
	"fmt"
	"strings"

	"email-service/shared/attachment"
	"email-service/shared/errors"
	"email-service/shared/template"
	"email-service/shared/utils"
)

// EmailProcessor 邮件处理器
type EmailProcessor struct {
	templateProcessor   *template.TemplateProcessor
	attachmentProcessor *attachment.AttachmentProcessor
}

// NewEmailProcessor 创建邮件处理器
func NewEmailProcessor() *EmailProcessor {
	return &EmailProcessor{
		templateProcessor:   template.NewTemplateProcessor(),
		attachmentProcessor: attachment.NewAttachmentProcessor(),
	}
}

// EmailRequest 邮件请求
type EmailRequest struct {
	To          []string                        `json:"to"`
	Cc          []string                        `json:"cc,omitempty"`
	Bcc         []string                        `json:"bcc,omitempty"`
	Subject     string                          `json:"subject"`
	Content     string                          `json:"content"`
	ContentType string                          `json:"content_type"`
	Template    *template.TemplateConfig        `json:"template,omitempty"`
	Attachments []attachment.AttachmentConfig   `json:"attachments,omitempty"`
	Priority    int                             `json:"priority"`
	Platform    string                          `json:"platform,omitempty"`
}

// ProcessedEmail 处理后的邮件
type ProcessedEmail struct {
	To          []string                           `json:"to"`
	Cc          []string                           `json:"cc"`
	Bcc         []string                           `json:"bcc"`
	Subject     string                             `json:"subject"`
	Content     string                             `json:"content"`
	ContentType string                             `json:"content_type"`
	Attachments []*attachment.ProcessedAttachment  `json:"attachments"`
	Priority    int                                `json:"priority"`
	Platform    string                             `json:"platform"`
}

// ValidationResult 验证结果
type ValidationResult struct {
	Valid    bool     `json:"valid"`
	Errors   []string `json:"errors"`
	Warnings []string `json:"warnings"`
}

// ProcessEmail 处理邮件请求
func (ep *EmailProcessor) ProcessEmail(req *EmailRequest) (*ProcessedEmail, error) {
	// 验证邮件请求
	if validation := ep.ValidateEmailRequest(req); !validation.Valid {
		return nil, errors.NewBusinessError(errors.ErrInvalidParams.Code, strings.Join(validation.Errors, "; "))
	}
	
	// 处理模板和内容
	renderResult, err := ep.templateProcessor.ProcessEmailContent(
		req.Subject,
		req.Content,
		req.Template,
		req.ContentType,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to process email content: %w", err)
	}
	
	// 处理附件
	var processedAttachments []*attachment.ProcessedAttachment
	if len(req.Attachments) > 0 {
		processedAttachments, err = ep.attachmentProcessor.ProcessAttachments(req.Attachments)
		if err != nil {
			return nil, fmt.Errorf("failed to process attachments: %w", err)
		}
	}
	
	// 设置默认值
	contentType := req.ContentType
	if contentType == "" {
		contentType = "html"
	}
	
	priority := req.Priority
	if priority == 0 {
		priority = 3
	}
	
	return &ProcessedEmail{
		To:          req.To,
		Cc:          req.Cc,
		Bcc:         req.Bcc,
		Subject:     renderResult.Subject,
		Content:     renderResult.Content,
		ContentType: contentType,
		Attachments: processedAttachments,
		Priority:    priority,
		Platform:    req.Platform,
	}, nil
}

// ValidateEmailRequest 验证邮件请求
func (ep *EmailProcessor) ValidateEmailRequest(req *EmailRequest) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}
	
	// 验证收件人
	if len(req.To) == 0 {
		result.Valid = false
		result.Errors = append(result.Errors, "at least one recipient is required")
	}
	
	// 验证邮箱格式
	invalidEmails := utils.ValidateEmails(req.To)
	if len(invalidEmails) > 0 {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("invalid email addresses in 'to': %s", strings.Join(invalidEmails, ", ")))
	}
	
	if len(req.Cc) > 0 {
		invalidEmails = utils.ValidateEmails(req.Cc)
		if len(invalidEmails) > 0 {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("invalid email addresses in 'cc': %s", strings.Join(invalidEmails, ", ")))
		}
	}
	
	if len(req.Bcc) > 0 {
		invalidEmails = utils.ValidateEmails(req.Bcc)
		if len(invalidEmails) > 0 {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("invalid email addresses in 'bcc': %s", strings.Join(invalidEmails, ", ")))
		}
	}
	
	// 验证主题
	if strings.TrimSpace(req.Subject) == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "subject is required")
	}
	
	// 验证内容
	if strings.TrimSpace(req.Content) == "" {
		result.Valid = false
		result.Errors = append(result.Errors, "content is required")
	}
	
	// 验证内容类型
	if req.ContentType != "" && !utils.IsValidContentType(req.ContentType) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid content type: "+req.ContentType)
	}
	
	// 验证优先级
	if req.Priority != 0 && !utils.IsValidPriority(req.Priority) {
		result.Valid = false
		result.Errors = append(result.Errors, "invalid priority: must be between 1 and 5")
	}
	
	// 验证附件
	if len(req.Attachments) > 0 {
		attachmentValidation := ep.attachmentProcessor.ValidateAttachments(req.Attachments)
		if !attachmentValidation.Valid {
			result.Valid = false
			result.Errors = append(result.Errors, attachmentValidation.Errors...)
		}
		result.Warnings = append(result.Warnings, attachmentValidation.Warnings...)
	}
	
	// 检查总收件人数量
	totalRecipients := len(req.To) + len(req.Cc) + len(req.Bcc)
	if totalRecipients > 100 {
		result.Warnings = append(result.Warnings, fmt.Sprintf("large number of recipients: %d", totalRecipients))
	}
	
	return result
}

// PreviewEmail 预览邮件
func (ep *EmailProcessor) PreviewEmail(req *EmailRequest) (*ProcessedEmail, error) {
	// 创建预览用的请求副本
	previewReq := *req
	
	// 如果有模板，进行预览渲染
	if req.Template != nil && req.Template.TemplateID != "" {
		// 使用模板预览功能
		isHTML := strings.ToLower(req.ContentType) == "html"
		previewContent, err := ep.templateProcessor.PreviewTemplate(req.Content, req.Template.Variables, isHTML)
		if err != nil {
			return nil, fmt.Errorf("failed to preview template: %w", err)
		}
		previewReq.Content = previewContent
	}
	
	// 处理邮件（不包含实际附件内容）
	previewReq.Attachments = nil
	
	return ep.ProcessEmail(&previewReq)
}

// GetTemplateVariables 获取模板变量
func (ep *EmailProcessor) GetTemplateVariables(content string) []string {
	return ep.templateProcessor.ExtractVariables(content)
}

// RegisterTemplate 注册模板
func (ep *EmailProcessor) RegisterTemplate(id, content string, isHTML bool) error {
	if isHTML {
		return ep.templateProcessor.RegisterHTMLTemplate(id, content)
	} else {
		return ep.templateProcessor.RegisterTextTemplate(id, content)
	}
}

// GetAttachmentLimits 获取附件限制
func (ep *EmailProcessor) GetAttachmentLimits() map[string]interface{} {
	return ep.attachmentProcessor.GetLimits()
}

// SetAttachmentLimits 设置附件限制
func (ep *EmailProcessor) SetAttachmentLimits(maxFileSize int64, maxAttachments int, totalSizeLimit int64) {
	ep.attachmentProcessor.SetMaxFileSize(maxFileSize)
	ep.attachmentProcessor.SetMaxAttachments(maxAttachments)
	ep.attachmentProcessor.SetTotalSizeLimit(totalSizeLimit)
}

// GetAllowedAttachmentTypes 获取允许的附件类型
func (ep *EmailProcessor) GetAllowedAttachmentTypes() []string {
	return ep.attachmentProcessor.GetAllowedTypes()
}

// SetAllowedAttachmentTypes 设置允许的附件类型
func (ep *EmailProcessor) SetAllowedAttachmentTypes(types []string) {
	ep.attachmentProcessor.SetAllowedTypes(types)
}
