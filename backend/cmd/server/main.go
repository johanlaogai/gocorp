package main

import (
	"log"

	"b2b-website/internal/config"
	"b2b-website/internal/router"
	"b2b-website/pkg/database"
	pkgRedis "b2b-website/pkg/redis"
	"b2b-website/pkg/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化数据库
	db, err := database.InitDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	// 自动迁移
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// 初始化种子数据
	if err := database.SeedData(db); err != nil {
		log.Printf("Warning: Failed to seed data: %v", err)
	}

	// 初始化Redis
	_, err = pkgRedis.InitRedis(&cfg.Redis)
	if err != nil {
		log.Printf("Warning: Failed to connect Redis: %v", err)
	}

	// 初始化MinIO
	_, err = storage.InitMinIO(&cfg.MinIO)
	if err != nil {
		log.Printf("Warning: Failed to connect MinIO: %v", err)
	}

	// 创建Gin引擎
	r := gin.Default()

	// 设置路由
	router.SetupRouter(r)

	// 启动服务器
	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
