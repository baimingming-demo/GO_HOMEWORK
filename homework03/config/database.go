package config

import (
	"errors"
	"fmt"
	_ "log"
	"os"
	"time"

	"github.com/baimingming-demo/GO_HOMEWORK/homework03/models"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	_ "gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDatabase() error {
	// 加载 .env 文件
	if err := godotenv.Load("homework03/.env"); err != nil {
		return fmt.Errorf("load .env failed: %w", err)
	}

	// 获取数据库连接字符串
	dsn := os.Getenv("MYSQL_DSN")

	if dsn == "" {
		return errors.New("MYSQL_DSN is empty")
	}

	return InitWith(mysql.Open(dsn))

}

func InitWith(dialector gorm.Dialector) error {
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql database: %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Post{},
		&models.Comment{},
	); err != nil {
		return fmt.Errorf("auto migrate: %w", err)
	}

	DB = db
	return nil
}

func GetDB() *gorm.DB {
	if DB == nil {
		panic("database has not been initialized")
	}
	return DB
}
