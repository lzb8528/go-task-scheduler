package scheduler

import (
	"fmt"
	"task-scheduler/models"
	"task-scheduler/storage"
	"task-scheduler/worker"
	"time"
)

// Scheduler 调度器，连接时间轮和Worker池
type Scheduler struct {
	tw     *TimingWheel
	pool   *worker.Pool
	store  *storage.Store
	stopCh chan struct{}
}

// NewScheduler 创建调度器
func NewScheduler(store *storage.Store, pool *worker.Pool) *Scheduler {
	// 时间轮：60个槽，每槽1秒 => 精度1秒，最长支持无限延迟（靠round机制）
	tw := NewTimingWheel(60, time.Second)
	return &Scheduler{
		tw:     tw,
		pool:   pool,
		store:  store,
		stopCh: make(chan struct{}),
	}
}

// Start 启动调度器
func (s *Scheduler) Start() {
	s.tw.Start()

	// 系统启动时，从DB恢复待执行任务（防止宕机丢失）
	s.recoverPendingTasks()

	// 启动分发协程：监听到期任务，分发给Worker池
	go s.dispatch()

	fmt.Println("🚀 调度器已启动")
}

// Stop 停止调度器
func (s *Scheduler) Stop() {
	close(s.stopCh)
	s.tw.Stop()
	s.pool.Stop()
	fmt.Println("🛑 调度器已停止")
}

// SubmitTask 提交任务到调度器
func (s *Scheduler) SubmitTask(task *models.Task) error {
	// 1. 持久化到数据库
	if err := s.store.CreateTask(task); err != nil {
		return fmt.Errorf("保存任务失败: %w", err)
	}

	// 2. 加入时间轮
	s.tw.AddJob(Job{
		TaskID:      task.ID,
		ExecuteTime: task.ScheduledAt,
	})

	fmt.Printf("✅ 任务[%d]提交成功: %s, 计划执行时间: %v\n",
		task.ID, task.Name, task.ScheduledAt.Format("2006-01-02 15:04:05"))
	return nil
}

// CancelTask 取消任务
func (s *Scheduler) CancelTask(taskID uint) error {
	// 1. 从时间轮移除
	s.tw.RemoveJob(taskID)

	// 2. 更新数据库状态
	return s.store.CancelTask(taskID)
}

// dispatch 监听时间轮的到期Channel，将任务分发给Worker池
func (s *Scheduler) dispatch() {
	expireCh := s.tw.ExpireChan()
	for {
		select {
		case <-s.stopCh:
			return
		case job := <-expireCh:
			// 查询任务详情
			task, err := s.store.GetTaskByID(job.TaskID)
			if err != nil {
				fmt.Printf("❌ 查询任务[%d]失败: %v\n", job.TaskID, err)
				continue
			}

			// 跳过已取消的任务
			if task.Status == models.StatusCancelled {
				fmt.Printf("⏭️  任务[%d]已取消，跳过执行\n", job.TaskID)
				continue
			}

			fmt.Printf("📤 任务[%d]到期，分发给Worker池\n", job.TaskID)
			// 提交给Worker池异步执行（非阻塞）
			s.pool.Submit(task)
		}
	}
}

// recoverPendingTasks 从数据库恢复未执行的任务（系统重启后调用）
func (s *Scheduler) recoverPendingTasks() {
	// 查询过去1小时内未执行的任务
	tasks, err := s.store.GetPendingTasks(time.Now().Add(time.Hour * 24))
	if err != nil {
		fmt.Printf("⚠️  恢复任务失败: %v\n", err)
		return
	}

	for _, task := range tasks {
		t := task // 避免循环变量问题
		s.tw.AddJob(Job{
			TaskID:      t.ID,
			ExecuteTime: t.ScheduledAt,
		})
	}
	fmt.Printf("🔄 恢复%d个待执行任务\n", len(tasks))
}
