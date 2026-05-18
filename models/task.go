package models

import (
	"time"
)

// TaskStatus 任务状态枚举
type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"   // 等待中
	StatusRunning   TaskStatus = "running"   // 执行中
	StatusSuccess   TaskStatus = "success"   // 成功
	StatusFailed    TaskStatus = "failed"    // 失败
	StatusCancelled TaskStatus = "cancelled" // 已取消
)

// TaskType 任务类型枚举
type TaskType string

const (
	TypeHTTPCallback TaskType = "http_callback" // HTTP回调
	TypePrintLog     TaskType = "print_log"     // 打印日志（演示用）
	TypeSendEmail    TaskType = "send_email"    // 发送邮件（模拟）
)

// Task 任务数据模型
type Task struct {
	ID          uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	Name        string     `gorm:"size:100;not null" json:"name"`
	Type        TaskType   `gorm:"size:50;not null" json:"type"`
	Params      string     `gorm:"type:text" json:"params"`      // JSON格式参数
	ScheduledAt time.Time  `gorm:"not null" json:"scheduled_at"` // 计划执行时间
	ExecutedAt  *time.Time `json:"executed_at,omitempty"`        // 实际执行时间
	Status      TaskStatus `gorm:"size:20;default:'pending'" json:"status"`
	Result      string     `gorm:"type:text" json:"result,omitempty"` // 执行结果/错误信息
	Duration    int64      `json:"duration_ms,omitempty"`             // 执行耗时(毫秒)
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// TableName 指定表名
func (Task) TableName() string {
	return "tasks"
}

// SubmitTaskRequest 提交任务的HTTP请求体
type SubmitTaskRequest struct {
	Name        string   `json:"name" binding:"required"`
	Type        TaskType `json:"type" binding:"required"`
	Params      string   `json:"params"`
	ScheduledAt string   `json:"scheduled_at" binding:"required"` // RFC3339格式时间字符串
}

// TaskResponse 任务响应体
type TaskResponse struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}
