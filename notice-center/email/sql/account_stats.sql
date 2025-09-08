CREATE TABLE `account_stats` (
    `account_id` VARCHAR(64) NOT NULL COMMENT '账号ID',
    `total_sent` INT DEFAULT 0 COMMENT '总发送数',
    `total_success` INT DEFAULT 0 COMMENT '总成功数',
    `total_failed` INT DEFAULT 0 COMMENT '总失败数',
    `last_sent_at` TIMESTAMP NULL COMMENT '最后发送时间',
    `hourly_sent` INT DEFAULT 0 COMMENT '当前小时发送数',
    `hourly_reset_at` TIMESTAMP NULL COMMENT '小时计数器重置时间',
    `success_rate` DECIMAL(5,2) DEFAULT 0.00 COMMENT '成功率',
    `avg_response_time` INT DEFAULT 0 COMMENT '平均响应时间(毫秒)',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`account_id`),
    KEY `idx_success_rate` (`success_rate`),
    KEY `idx_last_sent_at` (`last_sent_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='账号统计表';
