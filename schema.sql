-- ============================================
-- Beer 项目数据库建表脚本
-- 数据库：MySQL
-- 生成时间：2026-03-14
-- ============================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- ============================================
-- 1. 用户表 (users)
-- ============================================
DROP TABLE IF EXISTS `users`;
CREATE TABLE `users` (
  `user_id`      BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '用户 ID',
  `username`     VARCHAR(50)     NOT NULL              COMMENT '用户名',
  `password`     VARCHAR(255)    NOT NULL              COMMENT '密码（加密存储）',
  `email`        VARCHAR(100)    DEFAULT NULL          COMMENT '邮箱',
  `phone`        VARCHAR(20)     DEFAULT NULL          COMMENT '手机号',
  `balance`      DECIMAL(10, 2)  NOT NULL DEFAULT 0.00 COMMENT '余额',
  `status`       VARCHAR(20)     NOT NULL DEFAULT 'active' COMMENT '状态：active-正常/inactive-禁用',
  `created_at`   BIGINT          NOT NULL              COMMENT '创建时间（Unix 时间戳）',
  `updated_at`   BIGINT          DEFAULT NULL          COMMENT '更新时间（Unix 时间戳）',
  PRIMARY KEY (`user_id`),
  UNIQUE KEY `uk_username` (`username`),
  UNIQUE KEY `uk_email` (`email`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户表';

-- ============================================
-- 2. 购买记录表 (purchase_records)
-- ============================================
DROP TABLE IF EXISTS `purchase_records`;
CREATE TABLE `purchase_records` (
  `record_id`     BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '记录 ID',
  `user_id`       BIGINT UNSIGNED NOT NULL                COMMENT '用户 ID',
  `beer_type`     VARCHAR(50)     NOT NULL                COMMENT '啤酒类型',
  `quantity`      INT             NOT NULL                COMMENT '数量',
  `volume`        INT             NOT NULL                COMMENT '体积（毫升）',
  `amount`        DECIMAL(10, 2)  NOT NULL                COMMENT '金额',
  `purchase_time` BIGINT          NOT NULL                COMMENT '购买时间（Unix 时间戳）',
  `created_at`    BIGINT          NOT NULL                COMMENT '创建时间（Unix 时间戳）',
  PRIMARY KEY (`record_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_beer_type` (`beer_type`),
  KEY `idx_purchase_time` (`purchase_time`),
  CONSTRAINT `fk_purchase_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`user_id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='购买记录表';

-- ============================================
-- 3. 报警策略表 (alert_policies)
-- ============================================
DROP TABLE IF EXISTS `alert_policies`;
CREATE TABLE `alert_policies` (
  `policy_id`   BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '策略 ID',
  `name`        VARCHAR(100)    NOT NULL                COMMENT '策略名称',
  `condition`   VARCHAR(50)     NOT NULL                COMMENT '触发条件：temperature_gt/temperature_lt/humidity_gt/humidity_lt/water_level_danger',
  `threshold`   DECIMAL(10, 2)  NOT NULL                COMMENT '阈值',
  `action`      VARCHAR(50)     NOT NULL                COMMENT '动作：notify/stop_device/adjust',
  `created_at`  BIGINT          NOT NULL                COMMENT '创建时间（Unix 时间戳）',
  `updated_at`  BIGINT          DEFAULT NULL            COMMENT '更新时间（Unix 时间戳）',
  PRIMARY KEY (`policy_id`),
  KEY `idx_name` (`name`),
  KEY `idx_condition` (`condition`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报警策略表';

-- ============================================
-- 4. 报警记录表 (alert_records)
-- ============================================
DROP TABLE IF EXISTS `alert_records`;
CREATE TABLE `alert_records` (
  `alert_id`       BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '报警 ID',
  `policy_id`      BIGINT UNSIGNED NOT NULL                COMMENT '策略 ID',
  `device_id`      VARCHAR(50)     NOT NULL                COMMENT '设备 ID',
  `condition`      VARCHAR(50)     NOT NULL                COMMENT '触发条件',
  `current_value`  DECIMAL(10, 2)  NOT NULL                COMMENT '当前值',
  `threshold`      DECIMAL(10, 2)  NOT NULL                COMMENT '阈值',
  `status`         VARCHAR(20)     NOT NULL DEFAULT 'pending' COMMENT '状态：pending-待处理/handled-已处理',
  `triggered_at`   BIGINT          NOT NULL                COMMENT '触发时间（Unix 时间戳）',
  `handled_at`     BIGINT          DEFAULT NULL            COMMENT '处理时间（Unix 时间戳）',
  `handler`        VARCHAR(50)     DEFAULT NULL            COMMENT '处理人',
  `action`         VARCHAR(50)     DEFAULT NULL            COMMENT '处理动作',
  `remark`         VARCHAR(500)    DEFAULT NULL            COMMENT '备注',
  PRIMARY KEY (`alert_id`),
  KEY `idx_policy_id` (`policy_id`),
  KEY `idx_device_id` (`device_id`),
  KEY `idx_status` (`status`),
  KEY `idx_triggered_at` (`triggered_at`),
  CONSTRAINT `fk_alert_policy` FOREIGN KEY (`policy_id`) REFERENCES `alert_policies` (`policy_id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='报警记录表';

-- ============================================
-- 5. 设备状态表 (device_statuses)
-- ============================================
DROP TABLE IF EXISTS `device_statuses`;
CREATE TABLE `device_statuses` (
  `id`            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '自增 ID',
  `device_id`     VARCHAR(50)     NOT NULL                COMMENT '设备 ID',
  `status`        VARCHAR(20)     NOT NULL                COMMENT '状态：running-运行中/stopped-已停止/error-错误',
  `temperature`   DECIMAL(5, 2)   DEFAULT NULL            COMMENT '温度（摄氏度）',
  `humidity`      DECIMAL(5, 2)   DEFAULT NULL            COMMENT '湿度（百分比）',
  `water_level`   VARCHAR(20)     DEFAULT 'normal'        COMMENT '水位：normal-正常/danger-危险',
  `flow_speed`    DECIMAL(5, 2)   DEFAULT NULL            COMMENT '流速（升/分钟）',
  `last_updated`  BIGINT          NOT NULL                COMMENT '最后更新时间（Unix 时间戳）',
  `created_at`    BIGINT          NOT NULL                COMMENT '创建时间（Unix 时间戳）',
  `updated_at`    BIGINT          NOT NULL                COMMENT '更新时间（Unix 时间戳）',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_device_id` (`device_id`),
  KEY `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='设备状态表';

-- ============================================
-- 6. 用户充值记录表 (recharge_records)
-- ============================================
DROP TABLE IF EXISTS `recharge_records`;
CREATE TABLE `recharge_records` (
  `recharge_id` BIGINT UNSIGNED NOT NULL AUTO_INCREMENT COMMENT '充值记录 ID',
  `user_id`     BIGINT UNSIGNED NOT NULL                COMMENT '用户 ID',
  `amount`      DECIMAL(10, 2)  NOT NULL                COMMENT '充值金额',
  `balance_before` DECIMAL(10, 2) NOT NULL              COMMENT '充值前余额',
  `balance_after`  DECIMAL(10, 2) NOT NULL              COMMENT '充值后余额',
  `recharge_time`  BIGINT          NOT NULL                COMMENT '充值时间（Unix 时间戳）',
  `created_at`  BIGINT          NOT NULL                COMMENT '创建时间（Unix 时间戳）',
  PRIMARY KEY (`recharge_id`),
  KEY `idx_user_id` (`user_id`),
  KEY `idx_recharge_time` (`recharge_time`),
  CONSTRAINT `fk_recharge_user` FOREIGN KEY (`user_id`) REFERENCES `users` (`user_id`) ON DELETE CASCADE ON UPDATE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户充值记录表';

SET FOREIGN_KEY_CHECKS = 1;

-- ============================================
-- 初始化数据（可选）
-- ============================================

-- 插入默认报警策略
INSERT INTO `alert_policies` (`name`, `condition`, `threshold`, `action`, `created_at`) VALUES
('高温报警', 'temperature_gt', 80.00, 'notify', UNIX_TIMESTAMP()),
('低温报警', 'temperature_lt', 10.00, 'notify', UNIX_TIMESTAMP()),
('高湿度报警', 'humidity_gt', 85.00, 'notify', UNIX_TIMESTAMP()),
('危险水位报警', 'water_level_danger', 0.00, 'stop_device', UNIX_TIMESTAMP());

-- ============================================
-- 脚本结束
-- ============================================
