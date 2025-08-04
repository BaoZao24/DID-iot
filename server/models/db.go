package models

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
}

type DB struct {
	*gorm.DB
}

// InitDB 初始化数据库连接
func InitDB(config *Config) (*DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		config.DBUser,
		config.DBPassword,
		config.DBHost,
		config.DBPort,
		config.DBName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect database: %v", err)
	}

	// 自动迁移表结构
	err = db.AutoMigrate(&Device{}, &SensorData{}, &User{})
	if err != nil {
		return nil, fmt.Errorf("failed to migrate tables: %v", err)
	}

	return &DB{db}, nil
}
