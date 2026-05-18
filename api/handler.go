package api

import (
	"net/http"
	"strconv"
	"task-scheduler/models"
	"task-scheduler/scheduler"
	"task-scheduler/storage"
	"time"

	"github.com/gin-gonic/gin"
)

// Handler HTTP请求处理器
type Handler struct {
	scheduler *scheduler.Scheduler
	store     *storage.Store
}

// NewHandler 创建Handler
func NewHandler(s *scheduler.Scheduler, store *storage.Store) *Handler {
	return &Handler{
		scheduler: s,
		store:     store,
	}
}

// RegisterRoutes 注册路由
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		// 任务管理
		api.POST("/tasks", h.SubmitTask)       // 提交任务
		api.DELETE("/tasks/:id", h.CancelTask) // 取消任务
		api.GET("/tasks/:id", h.GetTask)       // 查询单个任务
		api.GET("/tasks", h.ListTasks)         // 查询任务列表
	}

	// 健康检查（演示用）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"time":    time.Now().Format("2006-01-02 15:04:05"),
			"message": "任务调度系统运行正常 🚀",
		})
	})
}

// SubmitTask 提交任务
// POST /api/v1/tasks
func (h *Handler) SubmitTask(c *gin.Context) {
	var req models.SubmitTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.TaskResponse{
			Code:    400,
			Message: "请求参数错误: " + err.Error(),
		})
		return
	}

	// 解析执行时间
	scheduledAt, err := time.Parse(time.RFC3339, req.ScheduledAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.TaskResponse{
			Code:    400,
			Message: "时间格式错误，请使用RFC3339格式，如: 2024-01-01T15:04:05+08:00",
		})
		return
	}

	// 不允许提交过去太久的任务
	if scheduledAt.Before(time.Now().Add(-time.Minute)) {
		c.JSON(http.StatusBadRequest, models.TaskResponse{
			Code:    400,
			Message: "执行时间不能是过去的时间",
		})
		return
	}

	task := &models.Task{
		Name:        req.Name,
		Type:        req.Type,
		Params:      req.Params,
		ScheduledAt: scheduledAt,
		Status:      models.StatusPending,
	}

	if err := h.scheduler.SubmitTask(task); err != nil {
		c.JSON(http.StatusInternalServerError, models.TaskResponse{
			Code:    500,
			Message: "提交任务失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.TaskResponse{
		Code:    201,
		Message: "任务提交成功",
		Data:    task,
	})
}

// CancelTask 取消任务
// DELETE /api/v1/tasks/:id
func (h *Handler) CancelTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.TaskResponse{
			Code: 400, Message: "无效的任务ID",
		})
		return
	}

	if err := h.scheduler.CancelTask(uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, models.TaskResponse{
			Code: 400, Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.TaskResponse{
		Code:    200,
		Message: "任务已取消",
	})
}

// GetTask 查询单个任务详情
// GET /api/v1/tasks/:id
func (h *Handler) GetTask(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.TaskResponse{
			Code: 400, Message: "无效的任务ID",
		})
		return
	}

	task, err := h.store.GetTaskByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, models.TaskResponse{
			Code: 404, Message: "任务不存在",
		})
		return
	}

	c.JSON(http.StatusOK, models.TaskResponse{
		Code:    200,
		Message: "查询成功",
		Data:    task,
	})
}

// ListTasks 查询任务列表
// GET /api/v1/tasks?page=1&size=10&status=pending
func (h *Handler) ListTasks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	status := c.Query("status")

	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	tasks, total, err := h.store.ListTasks(page, size, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.TaskResponse{
			Code: 500, Message: "查询失败: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.TaskResponse{
		Code:    200,
		Message: "查询成功",
		Data: gin.H{
			"total": total,
			"page":  page,
			"size":  size,
			"tasks": tasks,
		},
	})
}
