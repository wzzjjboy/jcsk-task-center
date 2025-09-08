CREATE TABLE `error_rules` (
    `id` VARCHAR(64) NOT NULL COMMENT '规则ID',
    `name` VARCHAR(100) NOT NULL COMMENT '规则名称',
    `description` TEXT COMMENT '规则描述',
    `platform` VARCHAR(50) COMMENT '适用平台，空表示所有平台',
    `priority` INT DEFAULT 100 COMMENT '优先级，数字越小优先级越高',
    `conditions` JSON NOT NULL COMMENT '规则条件',
    `actions` JSON NOT NULL COMMENT '规则动作',
    `enabled` BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    `created_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    `updated_at` TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    PRIMARY KEY (`id`),
    KEY `idx_platform_priority` (`platform`, `priority`),
    KEY `idx_enabled` (`enabled`),
    KEY `idx_priority` (`priority`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='错误处理规则表';
