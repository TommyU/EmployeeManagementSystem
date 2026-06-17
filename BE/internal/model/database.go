package model

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"employmanagement/ems/internal/config"
	"employmanagement/ems/internal/pkg/crypto"
	"employmanagement/ems/internal/pkg/logger"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func OpenDB(cfg *config.Config) (*gorm.DB, error) {
	if err := os.MkdirAll(filepath.Dir(cfg.Database.Path), 0o755); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(cfg.Database.Path), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := db.Exec("PRAGMA foreign_keys = ON").Error; err != nil {
		return nil, err
	}
	return db, nil
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&Employee{},
		&PayrollProfile{},
		&LeaveRecord{},
		&LeaveBalance{},
		&Asset{},
		&PayrollSheet{},
		&AuditLog{},
	)
}

func SeedAdmin(db *gorm.DB, cryptoSvc *crypto.Service) error {
	var count int64
	if err := db.Model(&Employee{}).Where("username = ?", "admin").Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := crypto.HashPassword("ems!123")
	if err != nil {
		return err
	}
	idEnc, err := cryptoSvc.Encrypt("440000000000000000")
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	contractEnd := time.Now().AddDate(3, 0, 0).Unix()
	admin := Employee{
		Username:             "admin",
		PasswordHash:         hash,
		RealName:             "系统管理员",
		Mobile:               "10000000000",
		IDCardEncrypted:      idEnc,
		Role:                 RoleAdmin,
		Status:               StatusActive,
		Department:           "管理层",
		Position:             "CEO",
		OnboardingTimestamp:  now,
		ContractEndTimestamp: contractEnd,
	}
	if err := db.Create(&admin).Error; err != nil {
		return err
	}
	logger.Info("seed admin user created (username=admin)")
	return nil
}

func PingDB(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("db handle: %w", err)
	}
	return sqlDB.Ping()
}
