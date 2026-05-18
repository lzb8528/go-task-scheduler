# 第一步: 安装Go依赖（含SQLite驱动）
go get gorm.io/driver/sqlite
go mod tidy

# 第二步: 启动系统（SQLite数据库文件会自动创建）
go run main.go

# 第三步: 新开PowerShell终端，运行演示脚本
powershell -ExecutionPolicy Bypass -File .\scripts\test_v3.ps1
