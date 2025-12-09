CREATE SCHEMA IF NOT EXISTS beer;

use beer;
-- 用户表
DROP TABLE IF EXISTS `user`;
CREATE TABLE `user`
(
    `user_id`    bigint       NOT NULL AUTO_INCREMENT COMMENT '用户ID',
    `username`   varchar(50)  NOT NULL COMMENT '用户名',
    `password`   varchar(255) NOT NULL COMMENT '密码',
    `email`      varchar(100) DEFAULT NULL COMMENT '邮箱',
    `phone`      varchar(20)  DEFAULT NULL COMMENT '手机号',
    `status`     varchar(20)  DEFAULT 'active' COMMENT '状态: active/inactive',
    `created_at` bigint       DEFAULT NULL COMMENT '创建时间',
    `updated_at` bigint       DEFAULT NULL COMMENT '更新时间',
    PRIMARY KEY (`user_id`),
    UNIQUE KEY `uk_username` (`username`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

-- 用户余额表
DROP TABLE IF EXISTS `user_balance`;
CREATE TABLE `user_balance`
(
    `user_id`    bigint         NOT NULL COMMENT '用户ID',
    `balance`    decimal(10, 2) NOT NULL DEFAULT '0.00' COMMENT '余额',
    `updated_at` bigint                  DEFAULT NULL COMMENT '更新时间',
    PRIMARY KEY (`user_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户余额表';

-- 购买记录表
DROP TABLE IF EXISTS `purchase_record`;
CREATE TABLE `purchase_record`
(
    `record_id`     bigint         NOT NULL AUTO_INCREMENT COMMENT '记录ID',
    `user_id`       bigint         NOT NULL COMMENT '用户ID',
    `beer_type`     varchar(50)    NOT NULL COMMENT '啤酒类型',
    `quantity`      int            NOT NULL COMMENT '数量',
    `amount`        decimal(10, 2) NOT NULL COMMENT '金额',
    `purchase_time` bigint         NOT NULL COMMENT '购买时间',
    PRIMARY KEY (`record_id`),
    KEY             `idx_user_id` (`user_id`),
    KEY             `idx_purchase_time` (`purchase_time`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='购买记录表';

-- 设备状态表
DROP TABLE IF EXISTS `device_status`;
CREATE TABLE `device_status`
(
    `device_id`    varchar(50) NOT NULL COMMENT '设备ID',
    `status`       varchar(20) NOT NULL DEFAULT 'stopped' COMMENT '状态: running/stopped/error',
    `temperature`  decimal(5, 2)        DEFAULT NULL COMMENT '温度',
    `humidity`     decimal(5, 2)        DEFAULT NULL COMMENT '湿度',
    `last_updated` bigint               DEFAULT NULL COMMENT '最后更新时间',
    PRIMARY KEY (`device_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='设备状态表';

-- 报警策略表
DROP TABLE IF EXISTS `alert_policy`;
CREATE TABLE `alert_policy`
(
    `policy_id`  bigint         NOT NULL AUTO_INCREMENT COMMENT '策略ID',
    `name`       varchar(100)   NOT NULL COMMENT '策略名称',
    `condition`  varchar(100)   NOT NULL COMMENT '触发条件',
    `threshold`  decimal(10, 2) NOT NULL COMMENT '阈值',
    `action`     varchar(255)   NOT NULL COMMENT '动作',
    `created_at` bigint DEFAULT NULL COMMENT '创建时间',
    `updated_at` bigint DEFAULT NULL COMMENT '更新时间',
    PRIMARY KEY (`policy_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报警策略表';

-- 报警记录表
DROP TABLE IF EXISTS `alert_record`;
CREATE TABLE `alert_record`
(
    `alert_id`      bigint         NOT NULL AUTO_INCREMENT COMMENT '报警ID',
    `policy_id`     bigint         NOT NULL COMMENT '策略ID',
    `device_id`     varchar(50)    NOT NULL COMMENT '设备ID',
    `condition`     varchar(100)   NOT NULL COMMENT '触发条件',
    `current_value` decimal(10, 2) NOT NULL COMMENT '当前值',
    `threshold`     decimal(10, 2) NOT NULL COMMENT '阈值',
    `status`        varchar(20)    NOT NULL DEFAULT 'pending' COMMENT '状态: pending/processed',
    `triggered_at`  bigint         NOT NULL COMMENT '触发时间',
    `handled_at`    bigint                  DEFAULT NULL COMMENT '处理时间',
    `handler`       varchar(50)             DEFAULT NULL COMMENT '处理人',
    `action`        varchar(255)            DEFAULT NULL COMMENT '处理动作',
    `remark`        varchar(255)            DEFAULT NULL COMMENT '备注',
    PRIMARY KEY (`alert_id`),
    KEY             `idx_device_id` (`device_id`),
    KEY             `idx_triggered_at` (`triggered_at`),
    KEY             `idx_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='报警记录表';