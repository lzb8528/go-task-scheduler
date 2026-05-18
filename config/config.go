package config


type Config struct {
	DB     DBConfig
	Server ServerConfig
	Worker WorkerConfig
}

type DBConfig struct {
	Driver string // "sqlite" 或 "mysql"
	DSN    string // 数据库连接字符串
}

type ServerConfig struct {
	Port int
}

type WorkerConfig struct {
	PoolSize int
}

// DefaultConfig 返回默认配置，便于课堂演示直接运行
func DefaultConfig() *Config {
	return &Config{
		DB: DBConfig{
			Driver: "sqlite",
			DSN:    "task_scheduler.db", // SQLite数据库文件，自动创建
		},
		Server: ServerConfig{
			Port: 8080,
		},
		Worker: WorkerConfig{
			PoolSize: 5, // 课堂演示用小池子，效果更直观
		},
	}
}
