package cleanup

import (
	"context"
	"fmt"
	"time"

	"email-service/shared/model"
	"github.com/zeromicro/go-zero/core/logx"
)

// CleanupService 数据清理服务
type CleanupService struct {
	emailTasksModel    model.EmailTasksModel
	emailAccountsModel model.EmailAccountsModel
	errorRulesModel    model.ErrorRulesModel
	logger             logx.Logger
}

// NewCleanupService 创建数据清理服务
func NewCleanupService(
	emailTasksModel model.EmailTasksModel,
	emailAccountsModel model.EmailAccountsModel,
	errorRulesModel model.ErrorRulesModel,
) *CleanupService {
	return &CleanupService{
		emailTasksModel:    emailTasksModel,
		emailAccountsModel: emailAccountsModel,
		errorRulesModel:    errorRulesModel,
		logger:             logx.WithContext(context.Background()),
	}
}

// CleanupConfig 清理配置
type CleanupConfig struct {
	// 邮件任务保留时间
	TaskRetentionDays int `json:"task_retention_days"`
	// 成功任务保留时间
	SuccessTaskRetentionDays int `json:"success_task_retention_days"`
	// 失败任务保留时间
	FailedTaskRetentionDays int `json:"failed_task_retention_days"`
	// 批量删除大小
	BatchSize int `json:"batch_size"`
	// 是否启用自动清理
	AutoCleanupEnabled bool `json:"auto_cleanup_enabled"`
	// 清理间隔（小时）
	CleanupIntervalHours int `json:"cleanup_interval_hours"`
}

// DefaultCleanupConfig 默认清理配置
func DefaultCleanupConfig() *CleanupConfig {
	return &CleanupConfig{
		TaskRetentionDays:        30,  // 默认保留30天
		SuccessTaskRetentionDays: 7,   // 成功任务保留7天
		FailedTaskRetentionDays:  30,  // 失败任务保留30天
		BatchSize:                100, // 批量删除100条
		AutoCleanupEnabled:       true,
		CleanupIntervalHours:     24, // 每24小时清理一次
	}
}

// CleanupResult 清理结果
type CleanupResult struct {
	TasksDeleted     int64     `json:"tasks_deleted"`
	AccountsDeleted  int64     `json:"accounts_deleted"`
	RulesDeleted     int64     `json:"rules_deleted"`
	StartTime        time.Time `json:"start_time"`
	EndTime          time.Time `json:"end_time"`
	Duration         string    `json:"duration"`
	Errors           []string  `json:"errors,omitempty"`
}

// CleanupTasks 清理邮件任务
func (cs *CleanupService) CleanupTasks(ctx context.Context, config *CleanupConfig) (*CleanupResult, error) {
	startTime := time.Now()
	result := &CleanupResult{
		StartTime: startTime,
		Errors:    make([]string, 0),
	}
	
	cs.logger.Infof("Starting email tasks cleanup with config: %+v", config)
	
	// 清理成功的任务
	if config.SuccessTaskRetentionDays > 0 {
		successCutoff := time.Now().AddDate(0, 0, -config.SuccessTaskRetentionDays)
		deleted, err := cs.cleanupTasksByStatus(ctx, "sent", successCutoff, config.BatchSize)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to cleanup success tasks: %v", err))
		} else {
			result.TasksDeleted += deleted
			cs.logger.Infof("Cleaned up %d successful tasks", deleted)
		}
	}
	
	// 清理失败的任务
	if config.FailedTaskRetentionDays > 0 {
		failedCutoff := time.Now().AddDate(0, 0, -config.FailedTaskRetentionDays)
		deleted, err := cs.cleanupTasksByStatus(ctx, "failed", failedCutoff, config.BatchSize)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to cleanup failed tasks: %v", err))
		} else {
			result.TasksDeleted += deleted
			cs.logger.Infof("Cleaned up %d failed tasks", deleted)
		}
	}
	
	// 清理取消的任务
	if config.TaskRetentionDays > 0 {
		cancelledCutoff := time.Now().AddDate(0, 0, -config.TaskRetentionDays)
		deleted, err := cs.cleanupTasksByStatus(ctx, "cancelled", cancelledCutoff, config.BatchSize)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to cleanup cancelled tasks: %v", err))
		} else {
			result.TasksDeleted += deleted
			cs.logger.Infof("Cleaned up %d cancelled tasks", deleted)
		}
	}
	
	endTime := time.Now()
	result.EndTime = endTime
	result.Duration = endTime.Sub(startTime).String()
	
	cs.logger.Infof("Email tasks cleanup completed. Deleted %d tasks in %s", result.TasksDeleted, result.Duration)
	
	return result, nil
}

// cleanupTasksByStatus 按状态清理任务
func (cs *CleanupService) cleanupTasksByStatus(ctx context.Context, status string, cutoffTime time.Time, batchSize int) (int64, error) {
	var totalDeleted int64
	
	for {
		// 查找需要删除的任务
		tasks, err := cs.emailTasksModel.FindTasksBeforeTime(ctx, status, cutoffTime, batchSize)
		if err != nil {
			return totalDeleted, fmt.Errorf("failed to find tasks for cleanup: %w", err)
		}
		
		if len(tasks) == 0 {
			break // 没有更多任务需要删除
		}
		
		// 批量删除任务
		for _, task := range tasks {
			err := cs.emailTasksModel.Delete(ctx, task.Id)
			if err != nil {
				cs.logger.Errorf("Failed to delete task %s: %v", task.Id, err)
				continue
			}
			totalDeleted++
		}
		
		// 如果删除的数量少于批量大小，说明已经删除完毕
		if len(tasks) < batchSize {
			break
		}
		
		// 短暂休息，避免对数据库造成过大压力
		time.Sleep(100 * time.Millisecond)
	}
	
	return totalDeleted, nil
}

// CleanupInactiveAccounts 清理不活跃账号
func (cs *CleanupService) CleanupInactiveAccounts(ctx context.Context, inactiveDays int) (*CleanupResult, error) {
	startTime := time.Now()
	result := &CleanupResult{
		StartTime: startTime,
		Errors:    make([]string, 0),
	}
	
	cs.logger.Infof("Starting inactive accounts cleanup (inactive for %d days)", inactiveDays)
	
	cutoffTime := time.Now().AddDate(0, 0, -inactiveDays)
	
	// 查找不活跃的账号
	accounts, err := cs.emailAccountsModel.FindInactiveAccounts(ctx, cutoffTime, 100)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to find inactive accounts: %v", err))
		return result, err
	}
	
	// 删除不活跃账号
	for _, account := range accounts {
		// 检查账号是否有未完成的任务
		hasPendingTasks, err := cs.emailTasksModel.HasPendingTasksForAccount(ctx, account.Id)
		if err != nil {
			cs.logger.Errorf("Failed to check pending tasks for account %s: %v", account.Id, err)
			continue
		}
		
		if hasPendingTasks {
			cs.logger.Infof("Skipping account %s due to pending tasks", account.Id)
			continue
		}
		
		// 删除账号
		err = cs.emailAccountsModel.Delete(ctx, account.Id)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to delete account %s: %v", account.Id, err))
			continue
		}
		
		result.AccountsDeleted++
		cs.logger.Infof("Deleted inactive account: %s", account.Id)
	}
	
	endTime := time.Now()
	result.EndTime = endTime
	result.Duration = endTime.Sub(startTime).String()
	
	cs.logger.Infof("Inactive accounts cleanup completed. Deleted %d accounts in %s", result.AccountsDeleted, result.Duration)
	
	return result, nil
}

// CleanupDisabledRules 清理禁用的规则
func (cs *CleanupService) CleanupDisabledRules(ctx context.Context, disabledDays int) (*CleanupResult, error) {
	startTime := time.Now()
	result := &CleanupResult{
		StartTime: startTime,
		Errors:    make([]string, 0),
	}
	
	cs.logger.Infof("Starting disabled rules cleanup (disabled for %d days)", disabledDays)
	
	cutoffTime := time.Now().AddDate(0, 0, -disabledDays)
	
	// 查找长期禁用的规则
	rules, err := cs.errorRulesModel.FindDisabledRulesBeforeTime(ctx, cutoffTime, 100)
	if err != nil {
		result.Errors = append(result.Errors, fmt.Sprintf("Failed to find disabled rules: %v", err))
		return result, err
	}
	
	// 删除禁用规则
	for _, rule := range rules {
		err = cs.errorRulesModel.Delete(ctx, rule.Id)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("Failed to delete rule %s: %v", rule.Id, err))
			continue
		}
		
		result.RulesDeleted++
		cs.logger.Infof("Deleted disabled rule: %s", rule.Id)
	}
	
	endTime := time.Now()
	result.EndTime = endTime
	result.Duration = endTime.Sub(startTime).String()
	
	cs.logger.Infof("Disabled rules cleanup completed. Deleted %d rules in %s", result.RulesDeleted, result.Duration)
	
	return result, nil
}

// FullCleanup 执行完整清理
func (cs *CleanupService) FullCleanup(ctx context.Context, config *CleanupConfig) (*CleanupResult, error) {
	startTime := time.Now()
	totalResult := &CleanupResult{
		StartTime: startTime,
		Errors:    make([]string, 0),
	}
	
	cs.logger.Info("Starting full cleanup")
	
	// 清理邮件任务
	taskResult, err := cs.CleanupTasks(ctx, config)
	if err != nil {
		totalResult.Errors = append(totalResult.Errors, fmt.Sprintf("Task cleanup failed: %v", err))
	} else {
		totalResult.TasksDeleted = taskResult.TasksDeleted
		totalResult.Errors = append(totalResult.Errors, taskResult.Errors...)
	}
	
	// 清理不活跃账号（30天未使用）
	accountResult, err := cs.CleanupInactiveAccounts(ctx, 30)
	if err != nil {
		totalResult.Errors = append(totalResult.Errors, fmt.Sprintf("Account cleanup failed: %v", err))
	} else {
		totalResult.AccountsDeleted = accountResult.AccountsDeleted
		totalResult.Errors = append(totalResult.Errors, accountResult.Errors...)
	}
	
	// 清理禁用规则（90天未启用）
	ruleResult, err := cs.CleanupDisabledRules(ctx, 90)
	if err != nil {
		totalResult.Errors = append(totalResult.Errors, fmt.Sprintf("Rule cleanup failed: %v", err))
	} else {
		totalResult.RulesDeleted = ruleResult.RulesDeleted
		totalResult.Errors = append(totalResult.Errors, ruleResult.Errors...)
	}
	
	endTime := time.Now()
	totalResult.EndTime = endTime
	totalResult.Duration = endTime.Sub(startTime).String()
	
	cs.logger.Infof("Full cleanup completed. Tasks: %d, Accounts: %d, Rules: %d, Duration: %s",
		totalResult.TasksDeleted, totalResult.AccountsDeleted, totalResult.RulesDeleted, totalResult.Duration)
	
	return totalResult, nil
}

// GetCleanupStats 获取清理统计信息
func (cs *CleanupService) GetCleanupStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// 统计各状态任务数量
	taskStats, err := cs.getTaskStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get task stats: %w", err)
	}
	stats["tasks"] = taskStats
	
	// 统计账号信息
	accountStats, err := cs.getAccountStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get account stats: %w", err)
	}
	stats["accounts"] = accountStats
	
	// 统计规则信息
	ruleStats, err := cs.getRuleStats(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get rule stats: %w", err)
	}
	stats["rules"] = ruleStats
	
	return stats, nil
}

// getTaskStats 获取任务统计
func (cs *CleanupService) getTaskStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// 统计各状态任务数量
	statuses := []string{"pending", "sending", "sent", "failed", "cancelled"}
	for _, status := range statuses {
		count, err := cs.emailTasksModel.CountByStatus(ctx, status)
		if err != nil {
			return nil, err
		}
		stats[status] = count
	}
	
	// 统计7天前的任务数量
	sevenDaysAgo := time.Now().AddDate(0, 0, -7)
	oldTasksCount, err := cs.emailTasksModel.CountTasksBeforeTime(ctx, sevenDaysAgo)
	if err != nil {
		return nil, err
	}
	stats["older_than_7_days"] = oldTasksCount
	
	// 统计30天前的任务数量
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	veryOldTasksCount, err := cs.emailTasksModel.CountTasksBeforeTime(ctx, thirtyDaysAgo)
	if err != nil {
		return nil, err
	}
	stats["older_than_30_days"] = veryOldTasksCount
	
	return stats, nil
}

// getAccountStats 获取账号统计
func (cs *CleanupService) getAccountStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// 统计各状态账号数量
	statuses := []string{"active", "disabled", "suspended"}
	for _, status := range statuses {
		count, err := cs.emailAccountsModel.CountByStatus(ctx, status)
		if err != nil {
			return nil, err
		}
		stats[status] = count
	}
	
	// 统计不活跃账号数量
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	inactiveCount, err := cs.emailAccountsModel.CountInactiveAccounts(ctx, thirtyDaysAgo)
	if err != nil {
		return nil, err
	}
	stats["inactive_30_days"] = inactiveCount
	
	return stats, nil
}

// getRuleStats 获取规则统计
func (cs *CleanupService) getRuleStats(ctx context.Context) (map[string]interface{}, error) {
	stats := make(map[string]interface{})
	
	// 统计启用和禁用规则数量
	enabledCount, err := cs.errorRulesModel.CountByEnabled(ctx, true)
	if err != nil {
		return nil, err
	}
	stats["enabled"] = enabledCount
	
	disabledCount, err := cs.errorRulesModel.CountByEnabled(ctx, false)
	if err != nil {
		return nil, err
	}
	stats["disabled"] = disabledCount
	
	// 统计长期禁用规则数量
	ninetyDaysAgo := time.Now().AddDate(0, 0, -90)
	longDisabledCount, err := cs.errorRulesModel.CountDisabledRulesBeforeTime(ctx, ninetyDaysAgo)
	if err != nil {
		return nil, err
	}
	stats["disabled_90_days"] = longDisabledCount
	
	return stats, nil
}
