package worker

import (
	"fmt"
	"task-scheduler/models"
	"task-scheduler/storage"
	"time"
)

// Pool Goroutine工作池
type Pool struct {
	size   int               // 池的大小（Goroutine数量）
	taskCh chan *models.Task // 任务队列Channel
	store  *storage.Store
	stopCh chan struct{}
}

// NewPool 创建Worker池
func NewPool(size int, store *storage.Store) *Pool {
	p := &Pool{
		size:   size,
		taskCh: make(chan *models.Task, size*10), // 缓冲区 = 池大小的10倍
		store:  store,
		stopCh: make(chan struct{}),
	}
	return p
}

// Start 启动固定数量的Worker Goroutine
func (p *Pool) Start() {
	for i := 1; i <= p.size; i++ {
		workerID := i
		go p.runWorker(workerID)
	}
	fmt.Printf("👷 Worker池已启动: %d个工作协程\n", p.size)
}

// Stop 停止Worker池
func (p *Pool) Stop() {
	close(p.stopCh)
}

// Submit 提交任务到Worker池（非阻塞，如果队列满则丢弃并报错）
func (p *Pool) Submit(task *models.Task) {
	select {
	case p.taskCh <- task:
		fmt.Printf("📥 任务[%d]已进入Worker队列\n", task.ID)
	default:
		// 队列已满，记录为失败
		fmt.Printf("❌ Worker队列已满，任务[%d]被丢弃\n", task.ID)
		_ = p.store.UpdateTaskStatus(task.ID, models.StatusFailed,
			"Worker队列已满，任务被丢弃", 0)
	}
}

// runWorker 单个Worker的主循环
func (p *Pool) runWorker(id int) {
	fmt.Printf("  └── Worker[%d] 启动，等待任务...\n", id)
	for {
		select {
		case <-p.stopCh:
			fmt.Printf("  └── Worker[%d] 停止\n", id)
			return
		case task := <-p.taskCh:
			p.execute(id, task)
		}
	}
}

// execute 执行具体任务
func (p *Pool) execute(workerID int, task *models.Task) {
	fmt.Printf("⚙️  Worker[%d] 开始执行任务[%d]: %s\n", workerID, task.ID, task.Name)

	// 1. 标记为执行中
	_ = p.store.SetTaskRunning(task.ID)

	startTime := time.Now()
	var (
		result string
		status models.TaskStatus
		err    error
	)

	// 2. 根据任务类型分发执行
	switch task.Type {
	case models.TypeHTTPCallback:
		result, err = executeHTTPCallback(task)
	case models.TypePrintLog:
		result, err = executePrintLog(task)
	case models.TypeSendEmail:
		result, err = executeSendEmail(task)
	default:
		result, err = executeDefault(task)
	}

	duration := time.Since(startTime).Milliseconds()

	// 3. 根据执行结果更新状态
	if err != nil {
		status = models.StatusFailed
		result = fmt.Sprintf("执行失败: %v", err)
		fmt.Printf("❌ Worker[%d] 任务[%d]执行失败: %v (耗时:%dms)\n",
			workerID, task.ID, err, duration)
	} else {
		status = models.StatusSuccess
		fmt.Printf("✅ Worker[%d] 任务[%d]执行成功 (耗时:%dms)\n",
			workerID, task.ID, duration)
	}

	// 4. 持久化执行结果
	_ = p.store.UpdateTaskStatus(task.ID, status, result, duration)
}

// ========== 各类型任务的执行逻辑 ==========

// executeHTTPCallback 执行HTTP回调任务
func executeHTTPCallback(task *models.Task) (string, error) {
	// 模拟HTTP请求耗时
	fmt.Printf("  📡 发送HTTP回调, 参数: %s\n", task.Params)
	time.Sleep(500 * time.Millisecond) // 模拟网络延迟
	return fmt.Sprintf("HTTP回调成功, 参数: %s", task.Params), nil
}

// executePrintLog 打印日志任务（最简单，适合演示）
func executePrintLog(task *models.Task) (string, error) {
	fmt.Printf("  📝 [任务日志] %s\n", task.Params)
	time.Sleep(200 * time.Millisecond) // 模拟执行耗时
	result := fmt.Sprintf("日志已打印: %s", task.Params)
	return result, nil
}

// executeSendEmail 模拟发送邮件
func executeSendEmail(task *models.Task) (string, error) {
	fmt.Printf("  📧 模拟发送邮件, 收件人参数: %s\n", task.Params)
	time.Sleep(800 * time.Millisecond) // 模拟邮件发送耗时
	return fmt.Sprintf("邮件发送成功, 参数: %s", task.Params), nil
}

// executeDefault 未知类型的默认处理
func executeDefault(task *models.Task) (string, error) {
	return fmt.Sprintf("执行默认逻辑, 类型: %s", task.Type), nil
}
