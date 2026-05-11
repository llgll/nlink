-- ============================================================================
-- NLink 数据库全新建表脚本（全局唯一 Code 版）
-- 版本: V2.0
-- 日期: 2025-01
-- 说明: 包含 user_code / device_code / alloc_code / rule_code 全局唯一业务Code
--       device_id 已重命名为 device_key（硬件标识）
-- 适用: 全新部署，直接执行即可
-- ============================================================================

-- 创建数据库
CREATE DATABASE IF NOT EXISTS `nlink_db`
  DEFAULT CHARACTER SET utf8mb4
  DEFAULT COLLATE utf8mb4_unicode_ci;

USE `nlink_db`;

-- ============================================================================
-- 1. 用户表
-- ============================================================================
CREATE TABLE `nl_user` (
  `id`            BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_code`     VARCHAR(32)   NOT NULL COMMENT '用户全局唯一业务Code（格式: USR_ULID）',
  `email`         VARCHAR(128)  NOT NULL COMMENT '邮箱（登录凭据）',
  `password_hash` VARCHAR(256)  NOT NULL COMMENT '密码哈希（bcrypt）',
  `nickname`      VARCHAR(64)   DEFAULT '' COMMENT '昵称',
  `status`        TINYINT       NOT NULL DEFAULT 0 COMMENT '0=未激活 1=正常 2=禁用',
  `created_at`    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`    DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_user_code` (`user_code`),
  UNIQUE KEY `uk_email` (`email`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- ============================================================================
-- 2. 用户Token表
-- ============================================================================
CREATE TABLE `nl_user_token` (
  `id`         BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `user_id`    BIGINT UNSIGNED NOT NULL COMMENT '用户ID（关联 nl_user.id）',
  `token`      VARCHAR(256)    NOT NULL COMMENT 'Token字符串',
  `status`     TINYINT         NOT NULL DEFAULT 1 COMMENT '0=失效 1=有效',
  `created_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at` DATETIME        NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_token` (`token`),
  KEY `idx_user` (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户Token表';

-- ============================================================================
-- 3. 设备主表
-- 说明: device_key = 硬件唯一标识（客户端上报，Windows为BIOS UUID）
--       device_code = 业务唯一标识（服务端生成，ULID格式，外部展示用）
--       内部 id 仅用于数据库关联和 QUIC 协议路由
-- ============================================================================
CREATE TABLE `nl_device` (
  `id`              BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `device_code`     VARCHAR(32)   NOT NULL COMMENT '设备全局唯一业务Code（格式: DEV_ULID，服务端生成）',
  `user_id`         BIGINT UNSIGNED NOT NULL COMMENT '所属用户ID（关联 nl_user.id）',
  `device_key`      VARCHAR(64)   NOT NULL COMMENT '设备硬件唯一标识（客户端上报，Windows=BIOS UUID）',
  `device_name`     VARCHAR(128)  DEFAULT '' COMMENT '设备名称',
  `group_name`      VARCHAR(64)   DEFAULT 'default' COMMENT '分组名称',
  `status`          TINYINT       NOT NULL DEFAULT 0 COMMENT '0=离线 1=在线',
  `os_type`         TINYINT       DEFAULT NULL COMMENT '操作系统: 1=Windows 2=Linux 3=macOS 4=Android 5=iOS',
  `virtual_ip`      VARCHAR(15)   DEFAULT NULL COMMENT '虚拟内网IP（通过 virtual_ip_assigned 消息分配）',
  `lan_ip`          VARCHAR(15)   DEFAULT NULL COMMENT '局域网IP',
  `lan_subnet`      VARCHAR(18)   DEFAULT NULL COMMENT '局域网网段',
  `public_ip`       VARCHAR(15)   DEFAULT NULL COMMENT '公网IP',
  `public_port`     INT           DEFAULT NULL COMMENT '公网端口',
  `nat_type`        VARCHAR(32)   DEFAULT NULL COMMENT 'NAT类型',
  `last_heartbeat`  DATETIME      DEFAULT NULL COMMENT '最后心跳时间',
  `client_version`  VARCHAR(32)   DEFAULT '' COMMENT '客户端版本号',
  `ipv6`            VARCHAR(45)   DEFAULT NULL COMMENT 'IPv6地址',
  `created_at`      DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`      DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_device_code` (`device_code`),
  UNIQUE KEY `uk_device_key` (`device_key`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`),
  KEY `idx_heartbeat` (`last_heartbeat`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备主表';

-- ============================================================================
-- 4. IP分配表
-- ============================================================================
CREATE TABLE `nl_ip_alloc` (
  `id`           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `alloc_code`   VARCHAR(32)   NOT NULL COMMENT 'IP分配记录全局唯一业务Code（格式: IPO_ULID）',
  `device_id`    BIGINT UNSIGNED NOT NULL COMMENT '设备ID（关联 nl_device.id，注意不是 device_key）',
  `user_id`      BIGINT UNSIGNED NOT NULL COMMENT '用户ID（关联 nl_user.id）',
  `virtual_ip`   VARCHAR(15)   NOT NULL COMMENT '虚拟内网IP',
  `subnet`       VARCHAR(18)   NOT NULL COMMENT '所属网段',
  `status`       TINYINT       NOT NULL DEFAULT 1 COMMENT '0=已释放 1=已分配',
  `bound_at`     DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT '绑定时间',
  `released_at`  DATETIME      DEFAULT NULL COMMENT '释放时间',
  `created_at`   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`   DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_alloc_code` (`alloc_code`),
  UNIQUE KEY `uk_virtual_ip` (`virtual_ip`),
  UNIQUE KEY `uk_device_id` (`device_id`),
  KEY `idx_user` (`user_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='IP分配表';

-- ============================================================================
-- 5. 服务配置表
-- ============================================================================
CREATE TABLE `nl_server_config` (
  `id`           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `config_key`   VARCHAR(64)  NOT NULL COMMENT '配置键',
  `config_value` TEXT         NOT NULL COMMENT '配置值',
  `description`  VARCHAR(256) DEFAULT '' COMMENT '描述',
  `updated_at`   DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  UNIQUE KEY `uk_config_key` (`config_key`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='服务配置表';

-- ============================================================================
-- 6. 端口转发规则表
-- ============================================================================
CREATE TABLE `nl_port_forward_rules` (
  `id`               BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
  `rule_code`        VARCHAR(32)   NOT NULL COMMENT '端口转发规则全局唯一业务Code（格式: PFR_ULID）',
  `user_id`          BIGINT UNSIGNED NOT NULL COMMENT '所属用户ID（关联 nl_user.id）',
  `rule_name`        VARCHAR(128)  NOT NULL DEFAULT '' COMMENT '规则名称',
  `source_device_id` BIGINT UNSIGNED NOT NULL COMMENT '源设备ID（关联 nl_device.id）',
  `target_device_id` BIGINT UNSIGNED NOT NULL COMMENT '目标设备ID（关联 nl_device.id）',
  `protocol`         VARCHAR(4)    NOT NULL DEFAULT 'tcp' COMMENT '协议: tcp / udp',
  `local_port`       INT UNSIGNED  NOT NULL COMMENT '源设备本地监听端口',
  `target_port`      INT UNSIGNED  NOT NULL COMMENT '目标设备服务端口',
  `status`           TINYINT       NOT NULL DEFAULT 1 COMMENT '0=禁用 1=启用',
  `created_at`       DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP,
  `updated_at`       DATETIME      NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  `deleted_at`       DATETIME      DEFAULT NULL COMMENT '软删除时间',
  UNIQUE KEY `uk_rule_code` (`rule_code`),
  UNIQUE KEY `uk_source_port` (`source_device_id`, `local_port`, `protocol`, `deleted_at`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_source_device` (`source_device_id`),
  KEY `idx_target_device` (`target_device_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='端口转发规则表';

-- ============================================================================
-- 完成
-- ============================================================================
SELECT 'NLink 数据库初始化完成（Code版 V2.0）' AS result;
