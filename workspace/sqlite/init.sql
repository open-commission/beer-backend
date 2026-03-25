-- SQLite 初始化脚本
-- 用于创建 beer 数据库的所有表结构

-- 用户表
CREATE TABLE IF NOT EXISTS `user` (
    `user_id` INTEGER PRIMARY KEY AUTOINCREMENT,
    `username` TEXT NOT NULL UNIQUE,
    `password` TEXT NOT NULL,
    `email` TEXT,
    `phone` TEXT,
    `status` TEXT DEFAULT 'active',
    `created_at` INTEGER,
    `updated_at` INTEGER
);

-- 用户余额表
CREATE TABLE IF NOT EXISTS `user_balance` (
    `user_id` INTEGER PRIMARY KEY,
    `balance` REAL DEFAULT 0.0,
    `updated_at` INTEGER,
    FOREIGN KEY (`user_id`) REFERENCES `user`(`user_id`)
);

-- 购买记录表
CREATE TABLE IF NOT EXISTS `purchase_record` (
    `record_id` INTEGER PRIMARY KEY AUTOINCREMENT,
    `user_id` INTEGER NOT NULL,
    `beer_type` TEXT NOT NULL,
    `quantity` INTEGER DEFAULT 0,
    `amount` REAL DEFAULT 0.0,
    `purchase_time` INTEGER,
    FOREIGN KEY (`user_id`) REFERENCES `user`(`user_id`)
);

-- 设备状态表
CREATE TABLE IF NOT EXISTS `device_status` (
    `device_id` TEXT PRIMARY KEY,
    `status` TEXT DEFAULT 'stopped',
    `temperature` REAL,
    `humidity` REAL,
    `last_updated` INTEGER
);

-- 报警策略表
CREATE TABLE IF NOT EXISTS `alert_policy` (
    `policy_id` INTEGER PRIMARY KEY AUTOINCREMENT,
    `name` TEXT NOT NULL,
    `condition` TEXT NOT NULL,
    `threshold` REAL DEFAULT 0.0,
    `action` TEXT NOT NULL,
    `created_at` INTEGER,
    `updated_at` INTEGER
);

-- 报警记录表
CREATE TABLE IF NOT EXISTS `alert_record` (
    `alert_id` INTEGER PRIMARY KEY AUTOINCREMENT,
    `policy_id` INTEGER NOT NULL,
    `device_id` TEXT NOT NULL,
    `condition` TEXT NOT NULL,
    `current_value` REAL DEFAULT 0.0,
    `threshold` REAL DEFAULT 0.0,
    `status` TEXT DEFAULT 'pending',
    `triggered_at` INTEGER,
    `handled_at` INTEGER,
    `handler` TEXT,
    `action` TEXT,
    `remark` TEXT,
    FOREIGN KEY (`policy_id`) REFERENCES `alert_policy`(`policy_id`),
    FOREIGN KEY (`device_id`) REFERENCES `device_status`(`device_id`)
);

-- 创建索引以提高查询性能
CREATE INDEX IF NOT EXISTS idx_purchase_record_user_id ON `purchase_record`(`user_id`);
CREATE INDEX IF NOT EXISTS idx_purchase_record_purchase_time ON `purchase_record`(`purchase_time`);
CREATE INDEX IF NOT EXISTS idx_alert_record_policy_id ON `alert_record`(`policy_id`);
CREATE INDEX IF NOT EXISTS idx_alert_record_status ON `alert_record`(`status`);
CREATE INDEX IF NOT EXISTS idx_user_username ON `user`(`username`);
