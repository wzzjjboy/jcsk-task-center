package rules

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"email-service/shared/errors"
	"email-service/shared/model"
)

// RuleEngine 规则引擎
type RuleEngine struct {
	rules []Rule
}

// NewRuleEngine 创建规则引擎
func NewRuleEngine() *RuleEngine {
	return &RuleEngine{
		rules: make([]Rule, 0),
	}
}

// Rule 规则接口
type Rule interface {
	GetID() string
	GetName() string
	GetPriority() int
	IsEnabled() bool
	Match(ctx *ExecutionContext) bool
	Execute(ctx *ExecutionContext) (*ExecutionResult, error)
}

// RuleCondition 规则条件
type RuleCondition struct {
	Field    string `json:"field"`    // error_code/error_message/platform/account_id
	Operator string `json:"operator"` // equals/contains/regex/gt/lt
	Value    string `json:"value"`
}

// RuleAction 规则动作
type RuleAction struct {
	Type   string                 `json:"type"`   // suspend_account/ban_domain/alert/retry
	Params map[string]interface{} `json:"params"`
}

// EmailRule 邮件规则实现
type EmailRule struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Platform    string          `json:"platform"`
	Priority    int             `json:"priority"`
	Conditions  []RuleCondition `json:"conditions"`
	Actions     []RuleAction    `json:"actions"`
	Enabled     bool            `json:"enabled"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// GetID 获取规则ID
func (r *EmailRule) GetID() string {
	return r.ID
}

// GetName 获取规则名称
func (r *EmailRule) GetName() string {
	return r.Name
}

// GetPriority 获取规则优先级
func (r *EmailRule) GetPriority() int {
	return r.Priority
}

// IsEnabled 检查规则是否启用
func (r *EmailRule) IsEnabled() bool {
	return r.Enabled
}

// Match 检查规则是否匹配
func (r *EmailRule) Match(ctx *ExecutionContext) bool {
	// 检查平台匹配
	if r.Platform != "" && r.Platform != ctx.Platform {
		return false
	}
	
	// 检查所有条件
	for _, condition := range r.Conditions {
		if !r.matchCondition(condition, ctx) {
			return false
		}
	}
	
	return true
}

// Execute 执行规则动作
func (r *EmailRule) Execute(ctx *ExecutionContext) (*ExecutionResult, error) {
	result := &ExecutionResult{
		RuleID:      r.ID,
		RuleName:    r.Name,
		Matched:     true,
		Actions:     r.Actions,
		ExecutedAt:  time.Now(),
		Result:      make(map[string]interface{}),
	}
	
	for _, action := range r.Actions {
		actionResult, err := r.executeAction(action, ctx)
		if err != nil {
			result.Result[action.Type+"_error"] = err.Error()
		} else {
			result.Result[action.Type] = actionResult
		}
	}
	
	return result, nil
}

// matchCondition 匹配单个条件
func (r *EmailRule) matchCondition(condition RuleCondition, ctx *ExecutionContext) bool {
	fieldValue := r.getFieldValue(condition.Field, ctx)
	
	switch condition.Operator {
	case "equals":
		return fieldValue == condition.Value
	case "contains":
		return strings.Contains(fieldValue, condition.Value)
	case "regex":
		matched, err := regexp.MatchString(condition.Value, fieldValue)
		return err == nil && matched
	case "gt":
		if fieldNum, err := strconv.ParseFloat(fieldValue, 64); err == nil {
			if conditionNum, err := strconv.ParseFloat(condition.Value, 64); err == nil {
				return fieldNum > conditionNum
			}
		}
		return false
	case "lt":
		if fieldNum, err := strconv.ParseFloat(fieldValue, 64); err == nil {
			if conditionNum, err := strconv.ParseFloat(condition.Value, 64); err == nil {
				return fieldNum < conditionNum
			}
		}
		return false
	default:
		return false
	}
}

// getFieldValue 获取字段值
func (r *EmailRule) getFieldValue(field string, ctx *ExecutionContext) string {
	switch field {
	case "error_code":
		return ctx.ErrorCode
	case "error_message":
		return ctx.ErrorMessage
	case "platform":
		return ctx.Platform
	case "account_id":
		return ctx.AccountID
	default:
		if value, exists := ctx.Context[field]; exists {
			return fmt.Sprintf("%v", value)
		}
		return ""
	}
}

// executeAction 执行单个动作
func (r *EmailRule) executeAction(action RuleAction, ctx *ExecutionContext) (interface{}, error) {
	switch action.Type {
	case "suspend_account":
		return r.executeSuspendAccount(action.Params, ctx)
	case "ban_domain":
		return r.executeBanDomain(action.Params, ctx)
	case "alert":
		return r.executeAlert(action.Params, ctx)
	case "retry":
		return r.executeRetry(action.Params, ctx)
	default:
		return nil, fmt.Errorf("unknown action type: %s", action.Type)
	}
}

// executeSuspendAccount 执行暂停账号动作
func (r *EmailRule) executeSuspendAccount(params map[string]interface{}, ctx *ExecutionContext) (interface{}, error) {
	duration := "1h" // 默认暂停1小时
	if d, exists := params["duration"]; exists {
		duration = fmt.Sprintf("%v", d)
	}
	
	// 解析暂停时间
	var suspendUntil time.Time
	if duration == "permanent" {
		suspendUntil = time.Now().AddDate(100, 0, 0) // 100年后
	} else {
		if d, err := time.ParseDuration(duration); err == nil {
			suspendUntil = time.Now().Add(d)
		} else {
			return nil, fmt.Errorf("invalid duration: %s", duration)
		}
	}
	
	return map[string]interface{}{
		"account_id":     ctx.AccountID,
		"suspend_until":  suspendUntil,
		"reason":         fmt.Sprintf("Suspended by rule: %s", r.Name),
	}, nil
}

// executeBanDomain 执行封禁域名动作
func (r *EmailRule) executeBanDomain(params map[string]interface{}, ctx *ExecutionContext) (interface{}, error) {
	// 从收件人地址中提取域名
	domains := make([]string, 0)
	for _, email := range ctx.Recipients {
		if parts := strings.Split(email, "@"); len(parts) == 2 {
			domain := strings.ToLower(parts[1])
			domains = append(domains, domain)
		}
	}
	
	temporary := false
	if t, exists := params["temporary"]; exists {
		if temp, ok := t.(bool); ok {
			temporary = temp
		}
	}
	
	return map[string]interface{}{
		"domains":   domains,
		"temporary": temporary,
		"reason":    fmt.Sprintf("Banned by rule: %s", r.Name),
	}, nil
}

// executeAlert 执行告警动作
func (r *EmailRule) executeAlert(params map[string]interface{}, ctx *ExecutionContext) (interface{}, error) {
	severity := "warning"
	if s, exists := params["severity"]; exists {
		severity = fmt.Sprintf("%v", s)
	}
	
	message := fmt.Sprintf("Rule '%s' triggered for account %s: %s", r.Name, ctx.AccountID, ctx.ErrorMessage)
	
	return map[string]interface{}{
		"severity": severity,
		"message":  message,
		"rule_id":  r.ID,
		"context":  ctx.Context,
	}, nil
}

// executeRetry 执行重试动作
func (r *EmailRule) executeRetry(params map[string]interface{}, ctx *ExecutionContext) (interface{}, error) {
	maxRetries := 3
	if m, exists := params["max_retries"]; exists {
		if max, ok := m.(int); ok {
			maxRetries = max
		}
	}
	
	delay := "5m"
	if d, exists := params["delay"]; exists {
		delay = fmt.Sprintf("%v", d)
	}
	
	return map[string]interface{}{
		"max_retries": maxRetries,
		"delay":       delay,
		"task_id":     ctx.TaskID,
	}, nil
}

// ExecutionContext 执行上下文
type ExecutionContext struct {
	TaskID       string            `json:"task_id"`
	AccountID    string            `json:"account_id"`
	Platform     string            `json:"platform"`
	ErrorCode    string            `json:"error_code"`
	ErrorMessage string            `json:"error_message"`
	Recipients   []string          `json:"recipients"`
	Context      map[string]string `json:"context"`
}

// ExecutionResult 执行结果
type ExecutionResult struct {
	RuleID     string                 `json:"rule_id"`
	RuleName   string                 `json:"rule_name"`
	Matched    bool                   `json:"matched"`
	Actions    []RuleAction           `json:"actions"`
	ExecutedAt time.Time              `json:"executed_at"`
	Result     map[string]interface{} `json:"result"`
}

// LoadRules 加载规则
func (re *RuleEngine) LoadRules(rules []Rule) {
	re.rules = rules
}

// AddRule 添加规则
func (re *RuleEngine) AddRule(rule Rule) {
	re.rules = append(re.rules, rule)
}

// ExecuteRules 执行规则匹配
func (re *RuleEngine) ExecuteRules(ctx *ExecutionContext) ([]*ExecutionResult, error) {
	var results []*ExecutionResult
	
	// 按优先级排序规则
	sortedRules := make([]Rule, len(re.rules))
	copy(sortedRules, re.rules)
	
	// 简单的冒泡排序（按优先级升序）
	for i := 0; i < len(sortedRules)-1; i++ {
		for j := 0; j < len(sortedRules)-i-1; j++ {
			if sortedRules[j].GetPriority() > sortedRules[j+1].GetPriority() {
				sortedRules[j], sortedRules[j+1] = sortedRules[j+1], sortedRules[j]
			}
		}
	}
	
	// 执行规则
	for _, rule := range sortedRules {
		if !rule.IsEnabled() {
			continue
		}
		
		if rule.Match(ctx) {
			result, err := rule.Execute(ctx)
			if err != nil {
				return results, fmt.Errorf("failed to execute rule %s: %w", rule.GetID(), err)
			}
			results = append(results, result)
		}
	}
	
	return results, nil
}

// CreateRuleFromModel 从数据库模型创建规则
func CreateRuleFromModel(errorRule *model.ErrorRules) (*EmailRule, error) {
	var conditions []RuleCondition
	if err := json.Unmarshal([]byte(errorRule.Conditions), &conditions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
	}
	
	var actions []RuleAction
	if err := json.Unmarshal([]byte(errorRule.Actions), &actions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal actions: %w", err)
	}
	
	platform := ""
	if errorRule.Platform.Valid {
		platform = errorRule.Platform.String
	}
	
	return &EmailRule{
		ID:          errorRule.Id,
		Name:        errorRule.Name,
		Description: errorRule.Description.String,
		Platform:    platform,
		Priority:    int(errorRule.Priority.Int64),
		Conditions:  conditions,
		Actions:     actions,
		Enabled:     errorRule.Enabled.Bool,
		CreatedAt:   errorRule.CreatedAt,
		UpdatedAt:   errorRule.UpdatedAt,
	}, nil
}
