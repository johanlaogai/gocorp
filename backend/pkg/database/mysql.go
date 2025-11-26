package database

import (
	"fmt"
	"log"
	"time"

	"b2b-website/internal/config"
	"b2b-website/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// InitDB 初始化数据库连接
func InitDB(cfg *config.DatabaseConfig) (*gorm.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)

	var logLevel logger.LogLevel
	logLevel = logger.Info

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 连接池设置
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	DB = db
	return db, nil
}

// AutoMigrate 自动迁移数据库表
func AutoMigrate(db *gorm.DB) error {
	log.Println("Running database migrations...")

	err := db.AutoMigrate(
		&model.User{},
		&model.Category{},
		&model.Tag{},
		&model.Product{},
		&model.Article{},
		&model.Page{},
		&model.FAQ{},
		&model.Review{},
		&model.Inquiry{},
		&model.Setting{},
		&model.Banner{},
	)

	if err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database migration completed")
	return nil
}

// SeedData 初始化种子数据
func SeedData(db *gorm.DB) error {
	// 检查是否已有管理员
	var count int64
	db.Model(&model.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	log.Println("Seeding initial data...")

	// 创建默认管理员
	admin := model.User{
		Username: "admin",
		Password: "admin123", // 会自动加密
		Email:    "admin@example.com",
		Name:     "管理员",
		Role:     "admin",
		IsActive: true,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}

	// 创建默认分类
	categories := []model.Category{
		{Name: "产品分类", Slug: "products", Type: "product"},
		{Name: "新闻动态", Slug: "news", Type: "article"},
		{Name: "行业资讯", Slug: "industry", Type: "article"},
	}
	for _, cat := range categories {
		db.Create(&cat)
	}

	// 创建默认页面
	pages := []model.Page{
		{Title: "关于我们", Slug: "about", Template: "about", Status: "published"},
		{Title: "联系我们", Slug: "contact", Template: "contact", Status: "published"},
	}
	for _, page := range pages {
		db.Create(&page)
	}

	// 创建默认设置
	settings := []model.Setting{
		{Key: "site_name", Value: "B2B企业官网", Type: "text", Group: "general"},
		{Key: "site_description", Value: "专业的B2B企业服务平台", Type: "text", Group: "seo"},
		{Key: "contact_email", Value: "contact@example.com", Type: "text", Group: "contact"},
		{Key: "contact_phone", Value: "+86 123 4567 8900", Type: "text", Group: "contact"},
		{Key: "contact_address", Value: "中国上海市浦东新区", Type: "text", Group: "contact"},
	}
	for _, setting := range settings {
		db.Create(&setting)
	}

	log.Println("Initial data seeded")
	return nil
}
