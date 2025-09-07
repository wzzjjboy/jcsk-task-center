-- 回滚初始化数据库表结构
-- Migration: 001_initial_schema
-- Description: 删除消息中心的核心表结构

-- 删除表的顺序需要考虑外键约束，先删除子表，再删除父表

-- 删除清理统计表
DROP TABLE IF EXISTS cleanup_stats;

-- 删除清理配置表
DROP TABLE IF EXISTS cleanup_configs;

-- 删除延时任务表
DROP TABLE IF EXISTS delay_tasks;

-- 删除消息处理状态跟踪表
DROP TABLE IF EXISTS message_process_status;

-- 删除消息处理日志表
DROP TABLE IF EXISTS message_logs;

-- 删除消息表
DROP TABLE IF EXISTS messages;

-- 删除消费者表
DROP TABLE IF EXISTS consumers;

-- 删除主题表
DROP TABLE IF EXISTS topics;
