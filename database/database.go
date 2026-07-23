package database

import (
	"fmt"
	"log"

	"dormitory-mgmt/config"
	"dormitory-mgmt/models"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect(cfg *config.Config) error {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPass, cfg.DBHost, cfg.DBPort, cfg.DBName)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}

	DB = db
	return migrateAndSeed()
}

func migrateAndSeed() error {
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Student{},
		&models.Building{},
		&models.Room{},
		&models.Allocation{},
		&models.Repair{},
	); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	var count int64
	DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		admin := models.User{
			Username: "admin",
			Password: string(hash),
			Role:     "admin",
		}
		if err := DB.Create(&admin).Error; err != nil {
			return fmt.Errorf("seed admin: %w", err)
		}
		log.Println("Default admin created: admin / admin123")
	}

	return nil
}
