package attachment

import (
	"encoding/base64"
	"fmt"
	"mime"
	"path/filepath"
	"strings"

	"email-service/shared/errors"
	"email-service/shared/utils"
)

// AttachmentProcessor 附件处理器
type AttachmentProcessor struct {
	maxFileSize      int64    // 最大文件大小（字节）
	allowedTypes     []string // 允许的文件类型
	maxAttachments   int      // 最大附件数量
	totalSizeLimit   int64    // 总大小限制
}

// NewAttachmentProcessor 创建附件处理器
func NewAttachmentProcessor() *AttachmentProcessor {
	return &AttachmentProcessor{
		maxFileSize:    10 * 1024 * 1024, // 10MB
		maxAttachments: 10,
		totalSizeLimit: 25 * 1024 * 1024, // 25MB
		allowedTypes: []string{
			// 文档类型
			"application/pdf",
			"application/msword",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document",
			"application/vnd.ms-excel",
			"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
			"application/vnd.ms-powerpoint",
			"application/vnd.openxmlformats-officedocument.presentationml.presentation",
			"text/plain",
			"text/csv",
			// 图片类型
			"image/jpeg",
			"image/png",
			"image/gif",
			"image/bmp",
			"image/webp",
			// 压缩文件
			"application/zip",
			"application/x-rar-compressed",
			"application/x-7z-compressed",
			// 其他
			"application/json",
			"application/xml",
		},
	}
}

// AttachmentConfig 附件配置
type AttachmentConfig struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Content     string `json:"content"` // base64编码
	Size        int64  `json:"size"`
}

// ProcessedAttachment 处理后的附件
type ProcessedAttachment struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	Content     []byte `json:"content"`
	Size        int64  `json:"size"`
}

// ValidationResult 验证结果
type ValidationResult struct {
	Valid   bool     `json:"valid"`
	Errors  []string `json:"errors"`
	Warnings []string `json:"warnings"`
}

// SetMaxFileSize 设置最大文件大小
func (ap *AttachmentProcessor) SetMaxFileSize(size int64) {
	ap.maxFileSize = size
}

// SetMaxAttachments 设置最大附件数量
func (ap *AttachmentProcessor) SetMaxAttachments(count int) {
	ap.maxAttachments = count
}

// SetTotalSizeLimit 设置总大小限制
func (ap *AttachmentProcessor) SetTotalSizeLimit(size int64) {
	ap.totalSizeLimit = size
}

// SetAllowedTypes 设置允许的文件类型
func (ap *AttachmentProcessor) SetAllowedTypes(types []string) {
	ap.allowedTypes = types
}

// ValidateAttachments 验证附件
func (ap *AttachmentProcessor) ValidateAttachments(attachments []AttachmentConfig) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}
	
	// 检查附件数量
	if len(attachments) > ap.maxAttachments {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("too many attachments: %d (max: %d)", len(attachments), ap.maxAttachments))
	}
	
	var totalSize int64
	
	for i, attachment := range attachments {
		// 验证文件名
		if attachment.FileName == "" {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("attachment %d: file name is required", i+1))
			continue
		}
		
		// 验证文件名安全性
		if !ap.isValidFileName(attachment.FileName) {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("attachment %d: invalid file name: %s", i+1, attachment.FileName))
			continue
		}
		
		// 验证内容类型
		if attachment.ContentType == "" {
			// 尝试从文件扩展名推断
			ext := filepath.Ext(attachment.FileName)
			contentType := mime.TypeByExtension(ext)
			if contentType == "" {
				result.Valid = false
				result.Errors = append(result.Errors, fmt.Sprintf("attachment %d: content type is required", i+1))
				continue
			}
			result.Warnings = append(result.Warnings, fmt.Sprintf("attachment %d: content type inferred from file extension: %s", i+1, contentType))
		}
		
		// 验证文件类型
		if !ap.isAllowedType(attachment.ContentType) {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("attachment %d: file type not allowed: %s", i+1, attachment.ContentType))
			continue
		}
		
		// 验证文件大小
		if attachment.Size > ap.maxFileSize {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("attachment %d: file too large: %s (max: %s)", 
				i+1, utils.FormatFileSize(attachment.Size), utils.FormatFileSize(ap.maxFileSize)))
			continue
		}
		
		// 验证base64内容
		if attachment.Content == "" {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("attachment %d: content is required", i+1))
			continue
		}
		
		// 验证base64编码
		decodedSize, err := ap.validateBase64Content(attachment.Content)
		if err != nil {
			result.Valid = false
			result.Errors = append(result.Errors, fmt.Sprintf("attachment %d: invalid base64 content: %v", i+1, err))
			continue
		}
		
		// 检查解码后的大小是否与声明的大小一致
		if attachment.Size > 0 && decodedSize != attachment.Size {
			result.Warnings = append(result.Warnings, fmt.Sprintf("attachment %d: declared size (%d) differs from actual size (%d)", 
				i+1, attachment.Size, decodedSize))
		}
		
		totalSize += decodedSize
	}
	
	// 检查总大小
	if totalSize > ap.totalSizeLimit {
		result.Valid = false
		result.Errors = append(result.Errors, fmt.Sprintf("total attachments size too large: %s (max: %s)", 
			utils.FormatFileSize(totalSize), utils.FormatFileSize(ap.totalSizeLimit)))
	}
	
	return result
}

// ProcessAttachments 处理附件
func (ap *AttachmentProcessor) ProcessAttachments(attachments []AttachmentConfig) ([]*ProcessedAttachment, error) {
	// 验证附件
	validation := ap.ValidateAttachments(attachments)
	if !validation.Valid {
		return nil, errors.NewBusinessError(errors.CodeEmailAttachmentTooLarge, strings.Join(validation.Errors, "; "))
	}
	
	var processed []*ProcessedAttachment
	
	for _, attachment := range attachments {
		// 解码base64内容
		content, err := base64.StdEncoding.DecodeString(attachment.Content)
		if err != nil {
			return nil, fmt.Errorf("failed to decode attachment %s: %w", attachment.FileName, err)
		}
		
		// 推断内容类型（如果未提供）
		contentType := attachment.ContentType
		if contentType == "" {
			ext := filepath.Ext(attachment.FileName)
			contentType = mime.TypeByExtension(ext)
		}
		
		processedAttachment := &ProcessedAttachment{
			FileName:    ap.sanitizeFileName(attachment.FileName),
			ContentType: contentType,
			Content:     content,
			Size:        int64(len(content)),
		}
		
		processed = append(processed, processedAttachment)
	}
	
	return processed, nil
}

// isValidFileName 验证文件名是否安全
func (ap *AttachmentProcessor) isValidFileName(fileName string) bool {
	// 检查文件名长度
	if len(fileName) == 0 || len(fileName) > 255 {
		return false
	}
	
	// 检查危险字符
	dangerousChars := []string{"..", "/", "\\", ":", "*", "?", "\"", "<", ">", "|"}
	for _, char := range dangerousChars {
		if strings.Contains(fileName, char) {
			return false
		}
	}
	
	// 检查是否以点开头（隐藏文件）
	if strings.HasPrefix(fileName, ".") {
		return false
	}
	
	return true
}

// sanitizeFileName 清理文件名
func (ap *AttachmentProcessor) sanitizeFileName(fileName string) string {
	// 移除危险字符
	result := strings.ReplaceAll(fileName, "..", "")
	result = strings.ReplaceAll(result, "/", "_")
	result = strings.ReplaceAll(result, "\\", "_")
	result = strings.ReplaceAll(result, ":", "_")
	result = strings.ReplaceAll(result, "*", "_")
	result = strings.ReplaceAll(result, "?", "_")
	result = strings.ReplaceAll(result, "\"", "_")
	result = strings.ReplaceAll(result, "<", "_")
	result = strings.ReplaceAll(result, ">", "_")
	result = strings.ReplaceAll(result, "|", "_")
	
	// 限制长度
	if len(result) > 255 {
		ext := filepath.Ext(result)
		name := strings.TrimSuffix(result, ext)
		if len(name) > 255-len(ext) {
			name = name[:255-len(ext)]
		}
		result = name + ext
	}
	
	return result
}

// isAllowedType 检查文件类型是否允许
func (ap *AttachmentProcessor) isAllowedType(contentType string) bool {
	for _, allowedType := range ap.allowedTypes {
		if strings.EqualFold(contentType, allowedType) {
			return true
		}
	}
	return false
}

// validateBase64Content 验证base64内容
func (ap *AttachmentProcessor) validateBase64Content(content string) (int64, error) {
	decoded, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return 0, err
	}
	return int64(len(decoded)), nil
}

// GetAllowedTypes 获取允许的文件类型
func (ap *AttachmentProcessor) GetAllowedTypes() []string {
	return ap.allowedTypes
}

// GetLimits 获取限制信息
func (ap *AttachmentProcessor) GetLimits() map[string]interface{} {
	return map[string]interface{}{
		"max_file_size":    ap.maxFileSize,
		"max_attachments":  ap.maxAttachments,
		"total_size_limit": ap.totalSizeLimit,
		"allowed_types":    ap.allowedTypes,
	}
}
