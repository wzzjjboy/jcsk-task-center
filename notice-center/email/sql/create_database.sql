-- 创建邮件服务数据库
CREATE DATABASE IF NOT EXISTS email_service 
CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;

-- 使用数据库
USE email_service;

-- 设置时区
SET time_zone = '+08:00';
