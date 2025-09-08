package email

import (
	"encoding/base64"
	"testing"

	"email-service/shared/attachment"
	"email-service/shared/template"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmailProcessor_ProcessEmail(t *testing.T) {
	processor := NewEmailProcessor()

	t.Run("Basic email processing", func(t *testing.T) {
		req := &EmailRequest{
			To:          []string{"user@example.com"},
			Subject:     "Test Email",
			Content:     "This is a test email",
			ContentType: "html",
			Priority:    3,
		}

		result, err := processor.ProcessEmail(req)
		require.NoError(t, err)
		assert.Equal(t, req.To, result.To)
		assert.Equal(t, req.Subject, result.Subject)
		assert.Equal(t, req.Content, result.Content)
		assert.Equal(t, req.ContentType, result.ContentType)
		assert.Equal(t, req.Priority, result.Priority)
	})

	t.Run("Email with template variables", func(t *testing.T) {
		req := &EmailRequest{
			To:      []string{"user@example.com"},
			Subject: "Hello {{name}}",
			Content: "Dear {{name}}, welcome to {{company}}!",
			Template: &template.TemplateConfig{
				Variables: map[string]string{
					"name":    "John Doe",
					"company": "Example Corp",
				},
			},
			ContentType: "html",
		}

		result, err := processor.ProcessEmail(req)
		require.NoError(t, err)
		assert.Equal(t, "Hello John Doe", result.Subject)
		assert.Equal(t, "Dear John Doe, welcome to Example Corp!", result.Content)
	})

	t.Run("Email with attachments", func(t *testing.T) {
		// 创建测试附件内容
		testContent := "This is a test file content"
		encodedContent := base64.StdEncoding.EncodeToString([]byte(testContent))

		req := &EmailRequest{
			To:      []string{"user@example.com"},
			Subject: "Email with attachment",
			Content: "Please find the attachment",
			Attachments: []attachment.AttachmentConfig{
				{
					FileName:    "test.txt",
					ContentType: "text/plain",
					Content:     encodedContent,
					Size:        int64(len(testContent)),
				},
			},
		}

		result, err := processor.ProcessEmail(req)
		require.NoError(t, err)
		assert.Len(t, result.Attachments, 1)
		assert.Equal(t, "test.txt", result.Attachments[0].FileName)
		assert.Equal(t, "text/plain", result.Attachments[0].ContentType)
		assert.Equal(t, []byte(testContent), result.Attachments[0].Content)
	})
}

func TestEmailProcessor_ValidateEmailRequest(t *testing.T) {
	processor := NewEmailProcessor()

	t.Run("Valid email request", func(t *testing.T) {
		req := &EmailRequest{
			To:      []string{"user@example.com"},
			Subject: "Test",
			Content: "Test content",
		}

		result := processor.ValidateEmailRequest(req)
		assert.True(t, result.Valid)
		assert.Empty(t, result.Errors)
	})

	t.Run("Missing recipients", func(t *testing.T) {
		req := &EmailRequest{
			Subject: "Test",
			Content: "Test content",
		}

		result := processor.ValidateEmailRequest(req)
		assert.False(t, result.Valid)
		assert.Contains(t, result.Errors[0], "at least one recipient is required")
	})

	t.Run("Invalid email format", func(t *testing.T) {
		req := &EmailRequest{
			To:      []string{"invalid-email"},
			Subject: "Test",
			Content: "Test content",
		}

		result := processor.ValidateEmailRequest(req)
		assert.False(t, result.Valid)
		assert.Contains(t, result.Errors[0], "invalid email addresses")
	})

	t.Run("Missing subject", func(t *testing.T) {
		req := &EmailRequest{
			To:      []string{"user@example.com"},
			Content: "Test content",
		}

		result := processor.ValidateEmailRequest(req)
		assert.False(t, result.Valid)
		assert.Contains(t, result.Errors[0], "subject is required")
	})

	t.Run("Missing content", func(t *testing.T) {
		req := &EmailRequest{
			To:      []string{"user@example.com"},
			Subject: "Test",
		}

		result := processor.ValidateEmailRequest(req)
		assert.False(t, result.Valid)
		assert.Contains(t, result.Errors[0], "content is required")
	})

	t.Run("Invalid priority", func(t *testing.T) {
		req := &EmailRequest{
			To:       []string{"user@example.com"},
			Subject:  "Test",
			Content:  "Test content",
			Priority: 10, // Invalid priority
		}

		result := processor.ValidateEmailRequest(req)
		assert.False(t, result.Valid)
		assert.Contains(t, result.Errors[0], "invalid priority")
	})
}

func TestEmailProcessor_PreviewEmail(t *testing.T) {
	processor := NewEmailProcessor()

	t.Run("Preview with template variables", func(t *testing.T) {
		req := &EmailRequest{
			To:      []string{"user@example.com"},
			Subject: "Hello {{name}}",
			Content: "Dear {{name}}, your order {{order_id}} is ready!",
			Template: &template.TemplateConfig{
				Variables: map[string]string{
					"name":     "Alice",
					"order_id": "12345",
				},
			},
		}

		result, err := processor.PreviewEmail(req)
		require.NoError(t, err)
		assert.Equal(t, "Hello Alice", result.Subject)
		assert.Equal(t, "Dear Alice, your order 12345 is ready!", result.Content)
	})
}

func TestEmailProcessor_GetTemplateVariables(t *testing.T) {
	processor := NewEmailProcessor()

	content := "Hello {{name}}, your {{item}} is ready. Total: {{amount}}"
	variables := processor.GetTemplateVariables(content)

	expectedVars := []string{"name", "item", "amount"}
	assert.ElementsMatch(t, expectedVars, variables)
}

func TestEmailProcessor_AttachmentLimits(t *testing.T) {
	processor := NewEmailProcessor()

	// 测试获取默认限制
	limits := processor.GetAttachmentLimits()
	assert.NotNil(t, limits)
	assert.Contains(t, limits, "max_file_size")
	assert.Contains(t, limits, "max_attachments")

	// 测试设置限制
	processor.SetAttachmentLimits(5*1024*1024, 5, 15*1024*1024)
	newLimits := processor.GetAttachmentLimits()
	assert.Equal(t, int64(5*1024*1024), newLimits["max_file_size"])
	assert.Equal(t, 5, newLimits["max_attachments"])
	assert.Equal(t, int64(15*1024*1024), newLimits["total_size_limit"])
}

func TestEmailProcessor_AllowedAttachmentTypes(t *testing.T) {
	processor := NewEmailProcessor()

	// 测试获取默认允许的类型
	types := processor.GetAllowedAttachmentTypes()
	assert.NotEmpty(t, types)
	assert.Contains(t, types, "application/pdf")
	assert.Contains(t, types, "image/jpeg")

	// 测试设置允许的类型
	newTypes := []string{"application/pdf", "text/plain"}
	processor.SetAllowedAttachmentTypes(newTypes)
	updatedTypes := processor.GetAllowedAttachmentTypes()
	assert.Equal(t, newTypes, updatedTypes)
}
