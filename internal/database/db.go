package database

import (
	"fmt"
	"log"
	"os"

	"bill-app-go/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func DSN(c Config) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.User, c.Password, c.Host, c.Port, c.DBName)
}

func Init(cfg Config) {
	dsn := DSN(cfg)
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	err = DB.AutoMigrate(
		&model.Project{},
		&model.SubProject{},
		&model.Catalog{},
		&model.Usage{},
		&model.Bill{},
		&model.BillItem{},
		&model.BillService{},
		&model.Config{},
	)
	if err != nil {
		log.Fatalf("failed to auto migrate: %v", err)
	}
	log.Println("database connected and migrated")
}

func InitFromEnv() {
	Init(Config{
		Host:     envOrDefault("DB_HOST", "localhost"),
		Port:     envOrDefault("DB_PORT", "3306"),
		User:     envOrDefault("DB_USER", "billapp"),
		Password: envOrDefault("DB_PASSWORD", "billapp123"),
		DBName:   envOrDefault("DB_NAME", "billapp"),
	})
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
