-- 邮件服务初始数据
USE email_service;

-- 插入默认数据清理配置
INSERT INTO data_cleanup_config (id, table_name, retention_days, enabled, cron_expr) VALUES
('cleanup_001', 'email_tasks', 90, TRUE, '0 2 * * *'),
('cleanup_002', 'task_status_history', 30, TRUE, '0 2 * * *'),
('cleanup_003', 'rule_execution_logs', 30, TRUE, '0 2 * * *'),
('cleanup_004', 'alert_history', 90, TRUE, '0 2 * * *'),
('cleanup_005', 'data_cleanup_logs', 365, TRUE, '0 2 * * *');

-- 插入默认错误处理规则
INSERT INTO error_rules (id, name, description, platform, priority, conditions, actions, enabled) VALUES
('rule_001', 'Gmail频率限制处理', '处理Gmail发送频率超限错误', 'gmail', 10, 
 '[{"field":"error_message","operator":"contains","value":"rate limit"}]',
 '[{"type":"suspend_account","params":{"duration":"1h","backoff_multiplier":2}}]', TRUE),

('rule_002', 'Outlook认证失败处理', '处理Outlook认证失败错误', 'outlook', 20,
 '[{"field":"error_code","operator":"equals","value":"535"}]',
 '[{"type":"suspend_account","params":{"duration":"permanent"}},{"type":"alert","params":{"severity":"critical"}}]', TRUE),

('rule_003', '垃圾邮件检测处理', '处理垃圾邮件检测错误', '', 30,
 '[{"field":"error_message","operator":"regex","value":"spam|junk|blocked"}]',
 '[{"type":"suspend_account","params":{"duration":"permanent"}},{"type":"ban_domain","params":{}},{"type":"alert","params":{"severity":"warning"}}]', TRUE),

('rule_004', '收件人不存在处理', '处理收件人不存在错误', '', 40,
 '[{"field":"error_code","operator":"equals","value":"550"}]',
 '[{"type":"ban_domain","params":{"temporary":true,"duration":"24h"}}]', TRUE),

('rule_005', '网络超时重试', '处理网络超时错误', '', 50,
 '[{"field":"error_message","operator":"contains","value":"timeout"}]',
 '[{"type":"retry","params":{"max_retries":3,"delay":"5m"}}]', TRUE);

-- 插入默认告警规则
INSERT INTO alert_rules (id, name, description, metric, condition_operator, threshold, duration, severity, labels, actions, enabled, cooldown) VALUES
('alert_001', '邮件发送成功率过低', '邮件发送成功率低于95%时触发告警', 'email_send_success_rate', 'lt', 95.00, '5m', 'warning',
 '{"time_window":"5m"}',
 '[{"type":"email","config":{"to":"admin@example.com","subject":"邮件发送成功率告警"}},{"type":"dingtalk","config":{"webhook":"https://oapi.dingtalk.com/robot/send?access_token=xxx"}}]', TRUE, '30m'),

('alert_002', '可用账号数量不足', '可用邮件账号数量少于3个时触发告警', 'email_accounts_total', 'lt', 3.00, '1m', 'critical',
 '{"status":"active"}',
 '[{"type":"email","config":{"to":"admin@example.com","subject":"可用账号不足告警"}},{"type":"sms","config":{"phone":"+86138****","message":"邮件服务可用账号不足"}}]', TRUE, '15m'),

('alert_003', 'API响应时间过长', 'API平均响应时间超过5秒时触发告警', 'http_request_duration_seconds', 'gt', 5.00, '3m', 'warning',
 '{"endpoint":"/api/v1/email/send"}',
 '[{"type":"webhook","config":{"url":"https://monitoring.example.com/webhook","method":"POST"}}]', TRUE, '20m'),

('alert_004', '系统内存使用率过高', '系统内存使用率超过85%时触发告警', 'system_memory_usage_percent', 'gt', 85.00, '2m', 'warning',
 '{}',
 '[{"type":"email","config":{"to":"ops@example.com","subject":"系统内存使用率告警"}}]', TRUE, '10m'),

('alert_005', '待处理任务积压', '待处理任务数量超过1000时触发告警', 'email_queue_pending_total', 'gt', 1000.00, '5m', 'critical',
 '{}',
 '[{"type":"email","config":{"to":"admin@example.com","subject":"任务积压告警"}},{"type":"dingtalk","config":{"webhook":"https://oapi.dingtalk.com/robot/send?access_token=xxx"}}]', TRUE, '30m');

-- 插入示例邮件账号（注意：实际使用时需要替换为真实的账号信息）
INSERT INTO email_accounts (id, name, platform, host, port, username, password, enable_ssl, weight, max_per_hour, status) VALUES
('account_001', 'Gmail测试账号1', 'gmail', 'smtp.gmail.com', 587, 'test1@gmail.com', 'encrypted_password_1', TRUE, 80, 100, 'disabled'),
('account_002', 'Gmail测试账号2', 'gmail', 'smtp.gmail.com', 587, 'test2@gmail.com', 'encrypted_password_2', TRUE, 70, 100, 'disabled'),
('account_003', 'Outlook测试账号1', 'outlook', 'smtp-mail.outlook.com', 587, 'test1@outlook.com', 'encrypted_password_3', TRUE, 60, 80, 'disabled'),
('account_004', 'QQ邮箱测试账号1', 'qq', 'smtp.qq.com', 587, 'test1@qq.com', 'encrypted_password_4', TRUE, 50, 50, 'disabled');

-- 插入对应的账号统计记录
INSERT INTO account_stats (account_id, total_sent, total_success, total_failed, success_rate) VALUES
('account_001', 0, 0, 0, 0.00),
('account_002', 0, 0, 0, 0.00),
('account_003', 0, 0, 0, 0.00),
('account_004', 0, 0, 0, 0.00);
