package db

import (
	"fmt"
	"log"

	"men/backend/internal/config"
	"men/backend/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewMySQL(cfg config.MySQLConfig) (*gorm.DB, error) {
	if !cfg.Enabled {
		return nil, nil
	}
	if cfg.Database == "" {
		return nil, fmt.Errorf("mysql database is required when mysql is enabled")
	}

	charset := cfg.Charset
	if charset == "" {
		charset = "utf8mb4"
	}
	port := cfg.Port
	if port == 0 {
		port = 3306
	}
	host := cfg.Host
	if host == "" {
		host = "127.0.0.1"
	}

	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		host,
		port,
		cfg.Database,
		charset,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	if cfg.AutoMigrate {
		if err := db.AutoMigrate(model.All()...); err != nil {
			return nil, fmt.Errorf("auto migrate: %w", err)
		}
		log.Println("mysql auto migration completed")
	}

	return db, nil
}
