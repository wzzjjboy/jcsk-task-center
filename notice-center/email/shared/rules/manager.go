package rules

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"email-service/shared/errors"
	"email-service/shared/model"
	"email-service/shared/utils"
)

// RuleManager 规则管理器
type RuleManager struct {
	errorRulesModel model.ErrorRulesModel
	engine          *RuleEngine
}

// NewRuleManager 创建规则管理器
func NewRuleManager(errorRulesModel model.ErrorRulesModel) *RuleManager {
	return &RuleManager{
		errorRulesModel: errorRulesModel,
		engine:          NewRuleEngine(),
	}
}

// CreateRuleRequest 创建规则请求
type CreateRuleRequest struct {
	Name        string          `json:"name" validate:"required"`
	Description string          `json:"description"`
	Platform    string          `json:"platform"`
	Priority    int             `json:"priority,optional,default=100"`
	Conditions  []RuleCondition `json:"conditions" validate:"required"`
	Actions     []RuleAction    `json:"actions" validate:"required"`
	Enabled     bool            `json:"enabled,optional,default=true"`
}

// UpdateRuleRequest 更新规则请求
type UpdateRuleRequest struct {
	ID          string          `json:"id" validate:"required"`
	Name        string          `json:"name,optional"`
	Description string          `json:"description,optional"`
	Platform    string          `json:"platform,optional"`
	Priority    int             `json:"priority,optional"`
	Conditions  []RuleCondition `json:"conditions,optional"`
	Actions     []RuleAction    `json:"actions,optional"`
	Enabled     *bool           `json:"enabled,optional"`
}

// RuleListRequest 规则列表请求
type RuleListRequest struct {
	Platform string `json:"platform,optional"`
	Enabled  *bool  `json:"enabled,optional"`
	Page     int    `json:"page,optional,default=1"`
	PageSize int    `json:"page_size,optional,default=10"`
}

// CreateRule 创建规则
func (rm *RuleManager) CreateRule(ctx context.Context, req *CreateRuleRequest) (*EmailRule, error) {
	// 验证请求
	if err := rm.validateCreateRuleRequest(req); err != nil {
		return nil, err
	}
	
	// 生成规则ID
	ruleId := utils.GenerateID("rule")
	
	// 序列化条件和动作
	conditionsJson, err := json.Marshal(req.Conditions)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal conditions: %w", err)
	}
	
	actionsJson, err := json.Marshal(req.Actions)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal actions: %w", err)
	}
	
	// 创建数据库记录
	errorRule := &model.ErrorRules{
		Id:          ruleId,
		Name:        req.Name,
		Description: sql.NullString{String: req.Description, Valid: req.Description != ""},
		Platform:    sql.NullString{String: req.Platform, Valid: req.Platform != ""},
		Priority:    sql.NullInt64{Int64: int64(req.Priority), Valid: true},
		Conditions:  string(conditionsJson),
		Actions:     string(actionsJson),
		Enabled:     sql.NullBool{Bool: req.Enabled, Valid: true},
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	
	// 保存到数据库
	_, err = rm.errorRulesModel.Insert(ctx, errorRule)
	if err != nil {
		return nil, fmt.Errorf("failed to insert error rule: %w", err)
	}
	
	// 创建规则对象
	rule, err := CreateRuleFromModel(errorRule)
	if err != nil {
		return nil, fmt.Errorf("failed to create rule from model: %w", err)
	}
	
	// 重新加载规则到引擎
	rm.reloadRules(ctx)
	
	return rule, nil
}

// UpdateRule 更新规则
func (rm *RuleManager) UpdateRule(ctx context.Context, req *UpdateRuleRequest) (*EmailRule, error) {
	// 查询现有规则
	existingRule, err := rm.errorRulesModel.FindOne(ctx, req.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to find rule: %w", err)
	}
	
	// 更新字段
	if req.Name != "" {
		existingRule.Name = req.Name
	}
	if req.Description != "" {
		existingRule.Description = sql.NullString{String: req.Description, Valid: true}
	}
	if req.Platform != "" {
		existingRule.Platform = sql.NullString{String: req.Platform, Valid: true}
	}
	if req.Priority > 0 {
		existingRule.Priority = sql.NullInt64{Int64: int64(req.Priority), Valid: true}
	}
	if req.Conditions != nil {
		conditionsJson, err := json.Marshal(req.Conditions)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal conditions: %w", err)
		}
		existingRule.Conditions = string(conditionsJson)
	}
	if req.Actions != nil {
		actionsJson, err := json.Marshal(req.Actions)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal actions: %w", err)
		}
		existingRule.Actions = string(actionsJson)
	}
	if req.Enabled != nil {
		existingRule.Enabled = sql.NullBool{Bool: *req.Enabled, Valid: true}
	}
	
	existingRule.UpdatedAt = time.Now()
	
	// 更新数据库
	err = rm.errorRulesModel.Update(ctx, existingRule)
	if err != nil {
		return nil, fmt.Errorf("failed to update rule: %w", err)
	}
	
	// 创建规则对象
	rule, err := CreateRuleFromModel(existingRule)
	if err != nil {
		return nil, fmt.Errorf("failed to create rule from model: %w", err)
	}
	
	// 重新加载规则到引擎
	rm.reloadRules(ctx)
	
	return rule, nil
}

// DeleteRule 删除规则
func (rm *RuleManager) DeleteRule(ctx context.Context, ruleId string) error {
	err := rm.errorRulesModel.Delete(ctx, ruleId)
	if err != nil {
		return fmt.Errorf("failed to delete rule: %w", err)
	}
	
	// 重新加载规则到引擎
	rm.reloadRules(ctx)
	
	return nil
}

// GetRule 获取规则详情
func (rm *RuleManager) GetRule(ctx context.Context, ruleId string) (*EmailRule, error) {
	errorRule, err := rm.errorRulesModel.FindOne(ctx, ruleId)
	if err != nil {
		return nil, fmt.Errorf("failed to find rule: %w", err)
	}
	
	rule, err := CreateRuleFromModel(errorRule)
	if err != nil {
		return nil, fmt.Errorf("failed to create rule from model: %w", err)
	}
	
	return rule, nil
}

// ListRules 获取规则列表
func (rm *RuleManager) ListRules(ctx context.Context, req *RuleListRequest) ([]*EmailRule, int64, error) {
	// 查询规则列表
	errorRules, err := rm.errorRulesModel.FindByConditions(ctx, req.Platform, req.Enabled, req.Page, req.PageSize)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find rules: %w", err)
	}
	
	// 查询总数
	total, err := rm.errorRulesModel.CountByConditions(ctx, req.Platform, req.Enabled)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count rules: %w", err)
	}
	
	// 转换为规则对象
	rules := make([]*EmailRule, 0, len(errorRules))
	for _, errorRule := range errorRules {
		rule, err := CreateRuleFromModel(errorRule)
		if err != nil {
			continue // 跳过无效规则
		}
		rules = append(rules, rule)
	}
	
	return rules, total, nil
}

// ProcessError 处理错误
func (rm *RuleManager) ProcessError(ctx context.Context, execCtx *ExecutionContext) ([]*ExecutionResult, error) {
	// 确保规则已加载
	if len(rm.engine.rules) == 0 {
		rm.reloadRules(ctx)
	}
	
	// 执行规则匹配
	results, err := rm.engine.ExecuteRules(execCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to execute rules: %w", err)
	}
	
	return results, nil
}

// reloadRules 重新加载规则到引擎
func (rm *RuleManager) reloadRules(ctx context.Context) error {
	// 查询所有启用的规则
	errorRules, err := rm.errorRulesModel.FindByConditions(ctx, "", nil, 1, 1000)
	if err != nil {
		return fmt.Errorf("failed to load rules: %w", err)
	}
	
	// 转换为规则对象
	rules := make([]Rule, 0, len(errorRules))
	for _, errorRule := range errorRules {
		rule, err := CreateRuleFromModel(errorRule)
		if err != nil {
			continue // 跳过无效规则
		}
		rules = append(rules, rule)
	}
	
	// 加载到引擎
	rm.engine.LoadRules(rules)
	
	return nil
}

// validateCreateRuleRequest 验证创建规则请求
func (rm *RuleManager) validateCreateRuleRequest(req *CreateRuleRequest) error {
	if req.Name == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "rule name is required")
	}
	
	if len(req.Conditions) == 0 {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "at least one condition is required")
	}
	
	if len(req.Actions) == 0 {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "at least one action is required")
	}
	
	// 验证条件
	for _, condition := range req.Conditions {
		if err := rm.validateCondition(condition); err != nil {
			return err
		}
	}
	
	// 验证动作
	for _, action := range req.Actions {
		if err := rm.validateAction(action); err != nil {
			return err
		}
	}
	
	return nil
}

// validateCondition 验证条件
func (rm *RuleManager) validateCondition(condition RuleCondition) error {
	validFields := []string{"error_code", "error_message", "platform", "account_id"}
	validOperators := []string{"equals", "contains", "regex", "gt", "lt"}
	
	// 验证字段
	fieldValid := false
	for _, field := range validFields {
		if condition.Field == field {
			fieldValid = true
			break
		}
	}
	if !fieldValid {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, fmt.Sprintf("invalid field: %s", condition.Field))
	}
	
	// 验证操作符
	operatorValid := false
	for _, operator := range validOperators {
		if condition.Operator == operator {
			operatorValid = true
			break
		}
	}
	if !operatorValid {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, fmt.Sprintf("invalid operator: %s", condition.Operator))
	}
	
	if condition.Value == "" {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, "condition value is required")
	}
	
	return nil
}

// validateAction 验证动作
func (rm *RuleManager) validateAction(action RuleAction) error {
	validTypes := []string{"suspend_account", "ban_domain", "alert", "retry"}
	
	// 验证动作类型
	typeValid := false
	for _, actionType := range validTypes {
		if action.Type == actionType {
			typeValid = true
			break
		}
	}
	if !typeValid {
		return errors.NewBusinessError(errors.ErrInvalidParams.Code, fmt.Sprintf("invalid action type: %s", action.Type))
	}
	
	return nil
}
