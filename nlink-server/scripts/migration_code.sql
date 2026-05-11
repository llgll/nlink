-- ============================================================================
-- NLink 数据库迁移脚本：引入全局唯一 Code
-- 版本: V1.0 → V2.0
-- 日期: 2025-01
-- 说明: 为现有数据库添加全局唯一 Code 字段，重命名 device_id → device_key
--       并为已有记录生成 Code
-- 执行方式: 在已有 nlink_db 数据库上执行，建议先备份数据库
-- 注意: 本脚本使用 UUID() 替代 ULID 生成 Code（纯SQL方案）
--       如需标准 ULID 格式，请使用 Go 迁移脚本 scripts/migration_code.go
-- ============================================================================

USE `nlink_db`;

-- ============================================================================
-- 前置检查：确认旧表存在
-- ============================================================================
SELECT '开始迁移...' AS step;

-- ============================================================================
-- STEP 1: nl_user 表 - 添加 user_code 字段
-- ============================================================================
ALTER TABLE `nl_user`
  ADD COLUMN `user_code` VARCHAR(32) DEFAULT NULL COMMENT '用户全局唯一业务Code（格式: USR_ULID）' AFTER `id`;

-- 为已有用户生成 Code
UPDATE `nl_user` SET `user_code` = CONCAT('USR_', REPLACE(UUID(), '-', ''))
WHERE `user_code` IS NULL;

-- 设为 NOT NULL 并添加唯一索引
ALTER TABLE `nl_user`
  MODIFY COLUMN `user_code` VARCHAR(32) NOT NULL COMMENT '用户全局唯一业务Code',
  ADD UNIQUE KEY `uk_user_code` (`user_code`);

SELECT 'nl_user 迁移完成' AS step;

-- ============================================================================
-- STEP 2: nl_device 表 - 添加 device_code，重命名 device_id → device_key
-- ============================================================================

-- 2.1 添加 device_code 字段
ALTER TABLE `nl_device`
  ADD COLUMN `device_code` VARCHAR(32) DEFAULT NULL COMMENT '设备全局唯一业务Code（格式: DEV_ULID）' AFTER `id`;

-- 2.2 重命名 device_id → device_key（硬件标识）
ALTER TABLE `nl_device`
  CHANGE COLUMN `device_id` `device_key` VARCHAR(64) NOT NULL COMMENT '设备硬件唯一标识（原device_id）';

-- 2.3 添加 ipv6 字段（如果不存在）
-- 注意: MySQL 不支持 IF NOT EXISTS 在 ALTER TABLE 中，如果已存在会报错，可忽略
ALTER TABLE `nl_device`
  ADD COLUMN `ipv6` VARCHAR(45) DEFAULT NULL COMMENT 'IPv6地址' AFTER `client_version`;

-- 2.4 为已有设备生成 Code
UPDATE `nl_device` SET `device_code` = CONCAT('DEV_', REPLACE(UUID(), '-', ''))
WHERE `device_code` IS NULL;

-- 2.5 设为 NOT NULL 并添加唯一索引
ALTER TABLE `nl_device`
  MODIFY COLUMN `device_code` VARCHAR(32) NOT NULL COMMENT '设备全局唯一业务Code',
  ADD UNIQUE KEY `uk_device_code` (`device_code`),
  ADD UNIQUE KEY `uk_device_key` (`device_key`);

-- 2.6 删除旧的 uk_device_id 唯一索引（如果存在）
-- 注意: 旧索引名可能是 uk_device_id 或 idx_device_id
-- 需要根据实际情况调整索引名称
-- ALTER TABLE `nl_device` DROP INDEX `uk_device_id`;

SELECT 'nl_device 迁移完成' AS step;

-- ============================================================================
-- STEP 3: nl_ip_alloc 表 - 添加 alloc_code 字段
-- ============================================================================
ALTER TABLE `nl_ip_alloc`
  ADD COLUMN `alloc_code` VARCHAR(32) DEFAULT NULL COMMENT 'IP分配记录全局唯一业务Code（格式: IPO_ULID）' AFTER `id`;

-- 为已有记录生成 Code
UPDATE `nl_ip_alloc` SET `alloc_code` = CONCAT('IPO_', REPLACE(UUID(), '-', ''))
WHERE `alloc_code` IS NULL;

-- 设为 NOT NULL 并添加唯一索引
ALTER TABLE `nl_ip_alloc`
  MODIFY COLUMN `alloc_code` VARCHAR(32) NOT NULL COMMENT 'IP分配记录全局唯一业务Code',
  ADD UNIQUE KEY `uk_alloc_code` (`alloc_code`);

SELECT 'nl_ip_alloc 迁移完成' AS step;

-- ============================================================================
-- STEP 4: nl_port_forward_rules 表 - 添加 rule_code 字段
-- ============================================================================
ALTER TABLE `nl_port_forward_rules`
  ADD COLUMN `rule_code` VARCHAR(32) DEFAULT NULL COMMENT '端口转发规则全局唯一业务Code（格式: PFR_ULID）' AFTER `id`;

-- 为已有记录生成 Code
UPDATE `nl_port_forward_rules` SET `rule_code` = CONCAT('PFR_', REPLACE(UUID(), '-', ''))
WHERE `rule_code` IS NULL;

-- 设为 NOT NULL 并添加唯一索引
ALTER TABLE `nl_port_forward_rules`
  MODIFY COLUMN `rule_code` VARCHAR(32) NOT NULL COMMENT '端口转发规则全局唯一业务Code',
  ADD UNIQUE KEY `uk_rule_code` (`rule_code`);

SELECT 'nl_port_forward_rules 迁移完成' AS step;

-- ============================================================================
-- STEP 5: 验证迁移结果
-- ============================================================================
SELECT '=== 迁移验证 ===' AS step;

SELECT 'nl_user' AS tbl,
  COUNT(*) AS total,
  SUM(CASE WHEN user_code IS NOT NULL AND user_code != '' THEN 1 ELSE 0 END) AS with_code
FROM `nl_user`
UNION ALL
SELECT 'nl_device' AS tbl,
  COUNT(*) AS total,
  SUM(CASE WHEN device_code IS NOT NULL AND device_code != '' THEN 1 ELSE 0 END) AS with_code
FROM `nl_device`
UNION ALL
SELECT 'nl_ip_alloc' AS tbl,
  COUNT(*) AS total,
  SUM(CASE WHEN alloc_code IS NOT NULL AND alloc_code != '' THEN 1 ELSE 0 END) AS with_code
FROM `nl_ip_alloc`
UNION ALL
SELECT 'nl_port_forward_rules' AS tbl,
  COUNT(*) AS total,
  SUM(CASE WHEN rule_code IS NOT NULL AND rule_code != '' THEN 1 ELSE 0 END) AS with_code
FROM `nl_port_forward_rules`;

-- ============================================================================
-- 迁移完成
-- ============================================================================
SELECT 'NLink 数据库迁移完成（Code版 V2.0）' AS result;
SELECT '注意: 本脚本使用 UUID 格式 Code，如需标准 ULID 格式请运行 Go 迁移脚本' AS note;
