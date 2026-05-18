package scheduler

import (
	"fmt"
	"sync"
	"time"
)

// Job 时间轮中的任务项
type Job struct {
	TaskID      uint
	ExecuteTime time.Time
	Round       int // 剩余圈数（用于长时间延迟的任务）
}

// TimingWheel 时间轮实现
// 原理：将时间分成N个槽，每个tick推进一个槽，到期的任务触发执行
type TimingWheel struct {
	slotNum    int           // 槽的数量（本项目用60，类比秒针）
	tickMs     time.Duration // 每个tick的时间间隔
	slots      [][]Job       // 每个槽存放的任务列表
	currentPos int           // 当前指针位置
	ticker     *time.Ticker
	addCh      chan Job  // 添加任务的Channel
	removeCh   chan uint // 删除任务的Channel（TaskID）
	expireCh   chan Job  // 到期任务输出Channel
	stopCh     chan struct{}
	mu         sync.Mutex
}

// NewTimingWheel 创建时间轮
// slotNum=60, tickMs=1s => 可以处理最长60秒内的精确调度
// 超过60秒的任务用round字段表示圈数
func NewTimingWheel(slotNum int, tickMs time.Duration) *TimingWheel {
	tw := &TimingWheel{
		slotNum:  slotNum,
		tickMs:   tickMs,
		slots:    make([][]Job, slotNum),
		addCh:    make(chan Job, 1000),
		removeCh: make(chan uint, 1000),
		expireCh: make(chan Job, 1000),
		stopCh:   make(chan struct{}),
	}
	// 初始化所有槽
	for i := range tw.slots {
		tw.slots[i] = make([]Job, 0)
	}
	return tw
}

// Start 启动时间轮（在独立协程中运行）
func (tw *TimingWheel) Start() {
	tw.ticker = time.NewTicker(tw.tickMs)
	go tw.run()
	fmt.Printf("⏰ 时间轮启动: %d个槽, 精度%v\n", tw.slotNum, tw.tickMs)
}

// Stop 停止时间轮
func (tw *TimingWheel) Stop() {
	tw.ticker.Stop()
	close(tw.stopCh)
}

// AddJob 向时间轮添加任务
func (tw *TimingWheel) AddJob(job Job) {
	tw.addCh <- job
}

// RemoveJob 从时间轮移除任务
func (tw *TimingWheel) RemoveJob(taskID uint) {
	tw.removeCh <- taskID
}

// ExpireChan 返回到期任务的输出Channel
func (tw *TimingWheel) ExpireChan() <-chan Job {
	return tw.expireCh
}

// run 时间轮主循环
func (tw *TimingWheel) run() {
	for {
		select {
		case <-tw.stopCh:
			fmt.Println("⏰ 时间轮已停止")
			return

		case <-tw.ticker.C:
			// 每次tick，推进指针，处理当前槽的到期任务
			tw.mu.Lock()
			tw.tickAndCollect()
			tw.mu.Unlock()

		case job := <-tw.addCh:
			// 将新任务放入对应槽
			tw.mu.Lock()
			tw.placeJob(job)
			tw.mu.Unlock()

		case taskID := <-tw.removeCh:
			// 从槽中删除任务
			tw.mu.Lock()
			tw.deleteJob(taskID)
			tw.mu.Unlock()
		}
	}
}

// tickAndCollect 推进时间轮并收集到期任务
func (tw *TimingWheel) tickAndCollect() {
	currentSlot := tw.slots[tw.currentPos]
	remaining := make([]Job, 0) // 还不到期的任务（round > 0）

	for _, job := range currentSlot {
		if job.Round <= 0 {
			// ✅ 任务到期，发送到执行Channel
			tw.expireCh <- job
		} else {
			// 还需再转一圈，减少round计数
			job.Round--
			remaining = append(remaining, job)
		}
	}

	tw.slots[tw.currentPos] = remaining
	tw.currentPos = (tw.currentPos + 1) % tw.slotNum
}

// placeJob 计算任务应该放入哪个槽
func (tw *TimingWheel) placeJob(job Job) {
	// 距离执行时间还有多少个tick
	delay := time.Until(job.ExecuteTime)
	if delay < 0 {
		delay = 0 // 已过期的任务立即执行
	}

	totalTicks := int(delay / tw.tickMs)
	round := totalTicks / tw.slotNum
	pos := (tw.currentPos + totalTicks%tw.slotNum) % tw.slotNum

	job.Round = round
	tw.slots[pos] = append(tw.slots[pos], job)

	fmt.Printf("📌 任务[%d]已放入时间轮: 槽位=%d, 圈数=%d, 延迟=%v\n",
		job.TaskID, pos, round, delay)
}

// deleteJob 从时间轮中删除任务
func (tw *TimingWheel) deleteJob(taskID uint) {
	for i, slot := range tw.slots {
		for j, job := range slot {
			if job.TaskID == taskID {
				tw.slots[i] = append(slot[:j], slot[j+1:]...)
				fmt.Printf("🗑️  任务[%d]已从时间轮移除\n", taskID)
				return
			}
		}
	}
}
