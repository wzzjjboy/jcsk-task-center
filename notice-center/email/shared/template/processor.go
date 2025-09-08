package template

import (
	"bytes"
	"fmt"
	"html/template"
	"regexp"
	"strings"
	textTemplate "text/template"

	"email-service/shared/errors"
	"email-service/shared/utils"
)

// TemplateProcessor 模板处理器
type TemplateProcessor struct {
	htmlTemplates map[string]*template.Template
	textTemplates map[string]*textTemplate.Template
}

// NewTemplateProcessor 创建模板处理器
func NewTemplateProcessor() *TemplateProcessor {
	return &TemplateProcessor{
		htmlTemplates: make(map[string]*template.Template),
		textTemplates: make(map[string]*textTemplate.Template),
	}
}

// TemplateConfig 模板配置
type TemplateConfig struct {
	TemplateID string            `json:"template_id"`
	Variables  map[string]string `json:"variables"`
}

// RenderResult 渲染结果
type RenderResult struct {
	Subject string `json:"subject"`
	Content string `json:"content"`
}

// RegisterHTMLTemplate 注册HTML模板
func (tp *TemplateProcessor) RegisterHTMLTemplate(id, content string) error {
	tmpl, err := template.New(id).Parse(content)
	if err != nil {
		return fmt.Errorf("failed to parse HTML template %s: %w", id, err)
	}

	tp.htmlTemplates[id] = tmpl
	return nil
}

// RegisterTextTemplate 注册文本模板
func (tp *TemplateProcessor) RegisterTextTemplate(id, content string) error {
	tmpl, err := textTemplate.New(id).Parse(content)
	if err != nil {
		return fmt.Errorf("failed to parse text template %s: %w", id, err)
	}

	tp.textTemplates[id] = tmpl
	return nil
}

// RenderHTML 渲染HTML模板
func (tp *TemplateProcessor) RenderHTML(templateID string, variables map[string]string) (string, error) {
	tmpl, exists := tp.htmlTemplates[templateID]
	if !exists {
		return "", errors.NewBusinessError(errors.CodeEmailTemplateNotFound, "HTML template not found: "+templateID)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, variables); err != nil {
		return "", fmt.Errorf("failed to render HTML template %s: %w", templateID, err)
	}

	return buf.String(), nil
}

// RenderText 渲染文本模板
func (tp *TemplateProcessor) RenderText(templateID string, variables map[string]string) (string, error) {
	tmpl, exists := tp.textTemplates[templateID]
	if !exists {
		return "", errors.NewBusinessError(errors.CodeEmailTemplateNotFound, "text template not found: "+templateID)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, variables); err != nil {
		return "", fmt.Errorf("failed to render text template %s: %w", templateID, err)
	}

	return buf.String(), nil
}

// RenderSimpleTemplate 渲染简单模板（变量替换）
func (tp *TemplateProcessor) RenderSimpleTemplate(content string, variables map[string]string) string {
	result := content

	// 使用正则表达式替换 {{variable}} 格式的变量
	re := regexp.MustCompile(`\{\{(\w+)\}\}`)
	result = re.ReplaceAllStringFunc(result, func(match string) string {
		// 提取变量名
		varName := strings.Trim(match, "{}")
		if value, exists := variables[varName]; exists {
			return value
		}
		return match // 如果变量不存在，保持原样
	})

	return result
}

// ValidateTemplate 验证模板语法
func (tp *TemplateProcessor) ValidateTemplate(content string, isHTML bool) error {
	if isHTML {
		_, err := template.New("validation").Parse(content)
		return err
	} else {
		_, err := textTemplate.New("validation").Parse(content)
		return err
	}
}

// ExtractVariables 从模板中提取变量
func (tp *TemplateProcessor) ExtractVariables(content string) []string {
	var variables []string
	variableMap := make(map[string]bool)

	// 提取 {{variable}} 格式的变量
	re := regexp.MustCompile(`\{\{(\w+)\}\}`)
	matches := re.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		if len(match) > 1 {
			varName := match[1]
			if !variableMap[varName] {
				variableMap[varName] = true
				variables = append(variables, varName)
			}
		}
	}

	return variables
}

// PreviewTemplate 预览模板
func (tp *TemplateProcessor) PreviewTemplate(content string, variables map[string]string, isHTML bool) (string, error) {
	// 验证模板语法
	if err := tp.ValidateTemplate(content, isHTML); err != nil {
		return "", fmt.Errorf("template syntax error: %w", err)
	}

	// 渲染模板
	if isHTML {
		tmpl, err := template.New("preview").Parse(content)
		if err != nil {
			return "", err
		}

		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, variables); err != nil {
			return "", err
		}
		return buf.String(), nil
	} else {
		tmpl, err := textTemplate.New("preview").Parse(content)
		if err != nil {
			return "", err
		}

		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, variables); err != nil {
			return "", err
		}
		return buf.String(), nil
	}
}

// SanitizeHTML 清理HTML内容
func (tp *TemplateProcessor) SanitizeHTML(content string) string {
	// 移除危险的HTML标签和属性
	dangerousTags := []string{
		"<script", "</script>",
		"<iframe", "</iframe>",
		"<object", "</object>",
		"<embed", "</embed>",
		"<form", "</form>",
		"<input", "</input>",
		"<button", "</button>",
	}

	result := content
	for _, tag := range dangerousTags {
		re := regexp.MustCompile(`(?i)` + regexp.QuoteMeta(tag))
		result = re.ReplaceAllString(result, "")
	}

	// 移除javascript:协议
	jsRe := regexp.MustCompile(`(?i)javascript:`)
	result = jsRe.ReplaceAllString(result, "")

	// 移除on*事件属性
	eventRe := regexp.MustCompile(`(?i)\s+on\w+\s*=\s*["'][^"']*["']`)
	result = eventRe.ReplaceAllString(result, "")

	return result
}

// ProcessEmailContent 处理邮件内容
func (tp *TemplateProcessor) ProcessEmailContent(subject, content string, config *TemplateConfig, contentType string) (*RenderResult, error) {
	var processedSubject, processedContent string
	var err error

	// 处理主题
	if config != nil && config.TemplateID != "" {
		// 使用模板渲染主题
		processedSubject = tp.RenderSimpleTemplate(subject, config.Variables)
	} else {
		processedSubject = subject
	}

	// 处理内容
	if config != nil && config.TemplateID != "" {
		// 使用模板渲染内容
		if strings.ToLower(contentType) == "html" {
			processedContent, err = tp.RenderHTML(config.TemplateID, config.Variables)
		} else {
			processedContent, err = tp.RenderText(config.TemplateID, config.Variables)
		}

		if err != nil {
			// 如果模板渲染失败，回退到简单变量替换
			processedContent = tp.RenderSimpleTemplate(content, config.Variables)
		}
	} else {
		// 简单变量替换
		if config != nil && config.Variables != nil {
			processedContent = tp.RenderSimpleTemplate(content, config.Variables)
		} else {
			processedContent = content
		}
	}

	// 清理HTML内容
	if strings.ToLower(contentType) == "html" {
		processedContent = tp.SanitizeHTML(processedContent)
	}

	// 清理主题
	processedSubject = utils.SanitizeString(processedSubject)

	return &RenderResult{
		Subject: processedSubject,
		Content: processedContent,
	}, nil
}
