CREATE TABLE `domain_blacklist` (
    `domain` VARCHAR(200) NOT NULL COMMENT '域名',
    `reason` VARCHAR(500) COMMENT '加入黑名单的原因',
    `rule_id` VARCHAR(64) COMMENT '触发的规则ID',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    PRIMARY KEY (`domain`),
    KEY `idx_created_at` (`created_at`),
    KEY `idx_rule_id` (`rule_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='域名黑名单表';
