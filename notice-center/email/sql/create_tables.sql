-- 邮件服务数据库表结构
USE jcsk_db;

-- 1. 邮件任务表
CREATE TABLE IF NOT EXISTS email_tasks (
    id VARCHAR(64) PRIMARY KEY COMMENT '任务ID',
    to_addresses JSON NOT NULL COMMENT '收件人地址列表',
    cc_addresses JSON COMMENT '抄送地址列表',
    bcc_addresses JSON COMMENT '密送地址列表',
    subject VARCHAR(500) NOT NULL COMMENT '邮件主题',
    content TEXT NOT NULL COMMENT '邮件内容',
    content_type VARCHAR(10) DEFAULT 'html' COMMENT '内容类型: html/text',
    template_config JSON COMMENT '模板配置',
    attachments JSON COMMENT '附件信息',
    priority INT DEFAULT 3 COMMENT '优先级 1-5',
    status VARCHAR(20) DEFAULT 'pending' COMMENT '状态: pending/sending/sent/failed/cancelled',
    account_id VARCHAR(64) COMMENT '使用的发送账号ID',
    platform VARCHAR(50) COMMENT '邮件平台',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    max_retry INT DEFAULT 3 COMMENT '最大重试次数',
    error_message TEXT COMMENT '错误信息',
    delay_time TIMESTAMP NULL COMMENT '延时发送时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    sent_at TIMESTAMP NULL COMMENT '发送时间',
    
    INDEX idx_status (status),
    INDEX idx_created_at (created_at),
    INDEX idx_account_id (account_id),
    INDEX idx_platform (platform),
    INDEX idx_delay_time (delay_time),
    INDEX idx_priority_status (priority, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='邮件任务表';

-- 2. 发件账号表
CREATE TABLE IF NOT EXISTS email_accounts (
    id VARCHAR(64) PRIMARY KEY COMMENT '账号ID',
    name VARCHAR(100) NOT NULL COMMENT '账号名称',
    platform VARCHAR(50) NOT NULL COMMENT '邮件平台: gmail/outlook/qq/163等',
    host VARCHAR(200) NOT NULL COMMENT 'SMTP服务器地址',
    port INT NOT NULL COMMENT 'SMTP端口',
    username VARCHAR(200) NOT NULL COMMENT '用户名',
    password VARCHAR(500) NOT NULL COMMENT '密码(加密存储)',
    enable_ssl BOOLEAN DEFAULT TRUE COMMENT '是否启用SSL',
    weight INT DEFAULT 50 COMMENT '权重 1-100',
    max_per_hour INT DEFAULT 100 COMMENT '每小时最大发送数',
    status VARCHAR(20) DEFAULT 'active' COMMENT '状态: active/disabled/suspended',
    suspend_until TIMESTAMP NULL COMMENT '暂停到什么时候',
    suspend_count INT DEFAULT 0 COMMENT '暂停次数',
    config JSON COMMENT '额外配置信息',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_platform_status (platform, status),
    INDEX idx_status (status),
    INDEX idx_weight (weight),
    UNIQUE KEY uk_platform_username (platform, username)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='发件账号表';

-- 3. 账号统计表
CREATE TABLE IF NOT EXISTS account_stats (
    account_id VARCHAR(64) PRIMARY KEY COMMENT '账号ID',
    total_sent INT DEFAULT 0 COMMENT '总发送数',
    total_success INT DEFAULT 0 COMMENT '总成功数',
    total_failed INT DEFAULT 0 COMMENT '总失败数',
    last_sent_at TIMESTAMP NULL COMMENT '最后发送时间',
    hourly_sent INT DEFAULT 0 COMMENT '当前小时发送数',
    hourly_reset_at TIMESTAMP NULL COMMENT '小时计数器重置时间',
    success_rate DECIMAL(5,2) DEFAULT 0.00 COMMENT '成功率',
    avg_response_time INT DEFAULT 0 COMMENT '平均响应时间(毫秒)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    

    INDEX idx_success_rate (success_rate),
    INDEX idx_last_sent_at (last_sent_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='账号统计表';

-- 4. 错误处理规则表
CREATE TABLE IF NOT EXISTS error_rules (
    id VARCHAR(64) PRIMARY KEY COMMENT '规则ID',
    name VARCHAR(100) NOT NULL COMMENT '规则名称',
    description TEXT COMMENT '规则描述',
    platform VARCHAR(50) COMMENT '适用平台，空表示所有平台',
    priority INT DEFAULT 100 COMMENT '优先级，数字越小优先级越高',
    conditions JSON NOT NULL COMMENT '规则条件',
    actions JSON NOT NULL COMMENT '规则动作',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    INDEX idx_platform_priority (platform, priority),
    INDEX idx_enabled (enabled),
    INDEX idx_priority (priority)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='错误处理规则表';

-- 5. 域名黑名单表
CREATE TABLE IF NOT EXISTS domain_blacklist (
    domain VARCHAR(200) PRIMARY KEY COMMENT '域名',
    reason VARCHAR(500) COMMENT '加入黑名单的原因',
    rule_id VARCHAR(64) COMMENT '触发的规则ID',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    
    INDEX idx_created_at (created_at),
    INDEX idx_rule_id (rule_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='域名黑名单表';

-- 6. 数据清理配置表
CREATE TABLE IF NOT EXISTS data_cleanup_config (
    id VARCHAR(64) PRIMARY KEY COMMENT '配置ID',
    table_name VARCHAR(100) NOT NULL COMMENT '表名',
    retention_days INT NOT NULL COMMENT '保留天数',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    cron_expr VARCHAR(100) DEFAULT '0 2 * * *' COMMENT 'Cron表达式',
    last_cleanup_at TIMESTAMP NULL COMMENT '最后清理时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    
    UNIQUE KEY uk_table_name (table_name),
    INDEX idx_enabled (enabled)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据清理配置表';

-- 7. 数据清理日志表
CREATE TABLE IF NOT EXISTS data_cleanup_logs (
    id VARCHAR(64) PRIMARY KEY COMMENT '日志ID',
    table_name VARCHAR(100) NOT NULL COMMENT '表名',
    cleanup_date DATE NOT NULL COMMENT '清理日期',
    records_deleted INT DEFAULT 0 COMMENT '删除记录数',
    execution_time_ms INT DEFAULT 0 COMMENT '执行时间(毫秒)',
    status VARCHAR(20) DEFAULT 'success' COMMENT '状态: success/failed',
    error_message TEXT COMMENT '错误信息',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',

    INDEX idx_table_cleanup_date (table_name, cleanup_date),
    INDEX idx_created_at (created_at),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='数据清理日志表';

-- 8. 告警规则表
CREATE TABLE IF NOT EXISTS alert_rules (
    id VARCHAR(64) PRIMARY KEY COMMENT '规则ID',
    name VARCHAR(100) NOT NULL COMMENT '规则名称',
    description TEXT COMMENT '规则描述',
    metric VARCHAR(100) NOT NULL COMMENT '监控指标名称',
    condition_operator VARCHAR(10) NOT NULL COMMENT '条件操作符: gt/lt/eq/ne',
    threshold DECIMAL(10,2) NOT NULL COMMENT '阈值',
    duration VARCHAR(20) DEFAULT '5m' COMMENT '持续时间',
    severity VARCHAR(20) DEFAULT 'warning' COMMENT '告警级别: info/warning/critical',
    labels JSON COMMENT '标签过滤条件',
    actions JSON NOT NULL COMMENT '告警动作配置',
    enabled BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    cooldown VARCHAR(20) DEFAULT '30m' COMMENT '冷却时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',

    INDEX idx_metric (metric),
    INDEX idx_enabled (enabled),
    INDEX idx_severity (severity)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='告警规则表';

-- 9. 告警历史表
CREATE TABLE IF NOT EXISTS alert_history (
    id VARCHAR(64) PRIMARY KEY COMMENT '告警ID',
    rule_id VARCHAR(64) NOT NULL COMMENT '规则ID',
    rule_name VARCHAR(100) NOT NULL COMMENT '规则名称',
    severity VARCHAR(20) NOT NULL COMMENT '告警级别',
    status VARCHAR(20) DEFAULT 'firing' COMMENT '状态: firing/resolved',
    message TEXT NOT NULL COMMENT '告警消息',
    value DECIMAL(10,2) NOT NULL COMMENT '触发值',
    threshold DECIMAL(10,2) NOT NULL COMMENT '阈值',
    labels JSON COMMENT '标签信息',
    actions JSON COMMENT '执行的动作',
    fired_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '触发时间',
    resolved_at TIMESTAMP NULL COMMENT '解决时间',
    duration_ms BIGINT COMMENT '持续时间(毫秒)',
    context JSON COMMENT '上下文信息',

    INDEX idx_rule_id (rule_id),
    INDEX idx_fired_at (fired_at),
    INDEX idx_status (status),
    INDEX idx_severity (severity)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='告警历史表';

-- 10. 任务状态历史表
CREATE TABLE IF NOT EXISTS task_status_history (
    id VARCHAR(64) PRIMARY KEY COMMENT '历史ID',
    task_id VARCHAR(64) NOT NULL COMMENT '任务ID',
    status VARCHAR(20) NOT NULL COMMENT '状态',
    message TEXT COMMENT '状态消息',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',

    INDEX idx_task_id (task_id),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='任务状态历史表';

-- 11. 规则执行日志表
CREATE TABLE IF NOT EXISTS rule_execution_logs (
    id VARCHAR(64) PRIMARY KEY COMMENT '日志ID',
    rule_id VARCHAR(64) NOT NULL COMMENT '规则ID',
    task_id VARCHAR(64) COMMENT '任务ID',
    account_id VARCHAR(64) COMMENT '账号ID',
    matched BOOLEAN NOT NULL COMMENT '是否匹配',
    actions JSON COMMENT '执行的动作',
    result JSON COMMENT '执行结果',
    error_message TEXT COMMENT '错误信息',
    execution_time_ms INT DEFAULT 0 COMMENT '执行时间(毫秒)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',

    INDEX idx_rule_id (rule_id),
    INDEX idx_task_id (task_id),
    INDEX idx_created_at (created_at),
    INDEX idx_matched (matched)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='规则执行日志表';
