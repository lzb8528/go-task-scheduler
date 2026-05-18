package storage

import (
	"fmt"
	"task-scheduler/config"
	"task-scheduler/models"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Store struct {
	db *gorm.DB
}

// NewStore 初始化数据库连接
func NewStore(cfg *config.Config) (*Store, error) {
	db, err := gorm.Open(sqlite.Open(cfg.DB.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 打印SQL，便于演示
	})
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 连接池配置
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 自动建表
	if err := db.AutoMigrate(&models.Task{}); err != nil {
		return nil, fmt.Errorf("自动迁移失败: %w", err)
	}

	fmt.Println("✅ 数据库连接成功（SQLite），表结构已就绪")
	return &Store{db: db}, nil
}

// CreateTask 创建新任务
func (s *Store) CreateTask(task *models.Task) error {
	return s.db.Create(task).Error
}

// GetTaskByID 根据ID查询任务
func (s *Store) GetTaskByID(id uint) (*models.Task, error) {
	var task models.Task
	err := s.db.First(&task, id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// CancelTask 取消任务（只能取消等待中的任务）
func (s *Store) CancelTask(id uint) error {
	result := s.db.Model(&models.Task{}).
		Where("id = ? AND status = ?", id, models.StatusPending).
		Update("status", models.StatusCancelled)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("任务不存在或已不在等待状态，无法取消")
	}
	return nil
}

// UpdateTaskStatus 更新任务状态
func (s *Store) UpdateTaskStatus(id uint, status models.TaskStatus,
	result string, duration int64) error {

	now := time.Now()
	updates := map[string]interface{}{
		"status":      status,
		"result":      result,
		"duration":    duration,
		"executed_at": now,
	}
	return s.db.Model(&models.Task{}).Where("id = ?", id).Updates(updates).Error
}

// SetTaskRunning 设置任务为执行中
func (s *Store) SetTaskRunning(id uint) error {
	return s.db.Model(&models.Task{}).
		Where("id = ?", id).
		Update("status", models.StatusRunning).Error
}

// GetPendingTasks 查询指定时间范围内待执行的任务
// 系统启动时用于恢复未执行的任务
func (s *Store) GetPendingTasks(before time.Time) ([]models.Task, error) {
	var tasks []models.Task
	err := s.db.Where("status = ? AND scheduled_at <= ?",
		models.StatusPending, before).Find(&tasks).Error
	return tasks, err
}

// ListTasks 分页查询任务列表
func (s *Store) ListTasks(page, pageSize int, status string) ([]models.Task, int64, error) {
	var tasks []models.Task
	var total int64

	query := s.db.Model(&models.Task{})
	if status != "" {
		query = query.Where("status = ?", status)
	}

	query.Count(&total)
	err := query.Order("created_at DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&tasks).Error

	return tasks, total, err
}
