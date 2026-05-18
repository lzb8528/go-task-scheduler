package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"task-scheduler/api"
	"task-scheduler/config"
	"task-scheduler/scheduler"
	"task-scheduler/storage"
	"task-scheduler/worker"

	"github.com/gin-gonic/gin"
)

func main() {
	printBanner()

	// 1. 加载配置
	cfg := config.DefaultConfig()

	// 2. 初始化存储层
	store, err := storage.NewStore(cfg)
	if err != nil {
		log.Fatalf("❌ 初始化存储失败: %v", err)
	}

	// 3. 创建并启动 Worker 池
	pool := worker.NewPool(cfg.Worker.PoolSize, store)
	pool.Start()

	// 4. 创建并启动调度器
	sched := scheduler.NewScheduler(store, pool)
	sched.Start()

	// 5. 初始化HTTP路由
	gin.SetMode(gin.ReleaseMode) // 演示时关闭Debug日志
	r := gin.Default()
	r.Use(corsMiddleware()) // 允许跨域，便于前端调试

	handler := api.NewHandler(sched, store)
	handler.RegisterRoutes(r)

	// 6. 启动HTTP服务器（非阻塞）
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	go func() {
		fmt.Printf("\n🌐 HTTP服务器启动: http://localhost:%d\n", cfg.Server.Port)
		fmt.Println("📖 API文档:")
		fmt.Println("   POST   /api/v1/tasks        提交任务")
		fmt.Println("   DELETE /api/v1/tasks/:id    取消任务")
		fmt.Println("   GET    /api/v1/tasks/:id    查询任务详情")
		fmt.Println("   GET    /api/v1/tasks        查询任务列表")
		fmt.Println("   GET    /health              健康检查")
		fmt.Println("\n按 Ctrl+C 退出...")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP服务器启动失败: %v", err)
		}
	}()

	// 7. 监听退出信号，优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("\n🛑 正在退出...")
	sched.Stop()
	fmt.Println("👋 系统已安全退出")
}

// corsMiddleware 跨域中间件
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// printBanner 打印启动Banner
func printBanner() {
	fmt.Println(`
╔═══════════════════════════════════════════╗
║     🕐 分布式任务调度系统                    ║
║     Distributed Task Scheduler v1.0       ║
║     基于时间轮 + Goroutine Pool 实现         ║
╚═══════════════════════════════════════════╝`)
}
