-- ==============================================
-- 分布式任务调度系统 - 数据库初始化脚本
-- 执行方式: mysql -u root -p < scripts/init.sql
-- ==============================================

CREATE DATABASE IF NOT EXISTS task_scheduler
    CHARACTER SET utf8mb4
    COLLATE utf8mb4_unicode_ci;

USE task_scheduler;

CREATE TABLE IF NOT EXISTS tasks (
    id           BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY COMMENT '任务ID',
    name         VARCHAR(100)    NOT NULL COMMENT '任务名称',
    type         VARCHAR(50)     NOT NULL COMMENT '任务类型: print_log/http_callback/send_email',
    params       TEXT COMMENT '任务参数(JSON格式)',
    scheduled_at DATETIME        NOT NULL COMMENT '计划执行时间',
    executed_at  DATETIME COMMENT '实际执行时间(执行后填充)',
    status       VARCHAR(20)     DEFAULT 'pending' COMMENT '状态: pending/running/success/failed/cancelled',
    result       TEXT COMMENT '执行结果或错误信息',
    duration     BIGINT          DEFAULT 0 COMMENT '执行耗时(毫秒)',
    created_at   DATETIME        NOT NULL COMMENT '创建时间',
    updated_at   DATETIME        NOT NULL COMMENT '最后更新时间',
    INDEX idx_status (status),
    INDEX idx_scheduled_at (scheduled_at),
    INDEX idx_status_time (status, scheduled_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='任务调度主表';

INSERT INTO tasks (name, type, params, scheduled_at, status, created_at, updated_at)
VALUES
    ('演示任务-打印日志', 'print_log', '这是一条演示日志', DATE_ADD(NOW(), INTERVAL 30 SECOND), 'pending', NOW(), NOW()),
    ('演示任务-HTTP回调', 'http_callback', '{\"url\":\"http://example.com\"}', DATE_ADD(NOW(), INTERVAL 60 SECOND), 'pending', NOW(), NOW()),
    ('演示任务-发送邮件', 'send_email', 'demo@example.com', DATE_ADD(NOW(), INTERVAL 90 SECOND), 'pending', NOW(), NOW()),
    ('历史任务-已成功', 'print_log', '历史日志内容', DATE_SUB(NOW(), INTERVAL 10 MINUTE), 'success', NOW(), NOW()),
    ('历史任务-已失败', 'http_callback', '{\"url\":\"http://bad-url.com\"}', DATE_SUB(NOW(), INTERVAL 5 MINUTE), 'failed', NOW(), NOW());

SELECT '✅ 数据库初始化完成' AS message;
SHOW TABLES;
SELECT id, name, type, status, scheduled_at FROM tasks;