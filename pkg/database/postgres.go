package database

import (
	"context"
	_ "embed"
	"time"

	"github.com/Jaruvat303/cashlog/cmd/config"
	"github.com/Jaruvat303/cashlog/internal/domain"
	"github.com/Jaruvat303/cashlog/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"
)

// InitPostgresDB ทำหน้าที่เปิดการเชื่อมต่อฐานข้อมูลตาม Config และส่งกลับ instance ของ *gorm.DB
func InitPostgresDB(ctx context.Context, cfg *config.Config, appLogger logger.Logger) *gorm.DB {
	if cfg.DBURL == "" {
		appLogger.Fatal("Configuration 'DB_URL' is required but found empty")
	}

	// ตั้งค่าการแสดง Log SQL
	var gormLogMode gormLogger.Interface
	if cfg.AppEnv != "production" {
		gormLogMode = gormLogger.Default.LogMode(gormLogger.Info)
	} else {
		gormLogMode = gormLogger.Default.LogMode(gormLogger.Error)
	}

	// เริ่มเปิดการเชื่อมต่อ
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  cfg.DBURL,
		PreferSimpleProtocol: true, //เพื่อป้องกัน Error จากการทำ Prepare Statement ซ้ำซ้อน
	}), &gorm.Config{
		Logger: gormLogMode,
		NowFunc: func() time.Time {
			return time.Now().Local()
		},
	})
	if err != nil {
		appLogger.Fatal("Failed to connect to PostgresSQL: %v", zap.Error(err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		appLogger.Fatal("Failed to retrieve generic SQL instance: %v", zap.Error(err))
	}

	// ตั้งค่า Connection Pool โดยหยิบค่ามาจากสัญญลักษณ์โตรงสร้างโดยตรง
	sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

	if err := sqlDB.Ping(); err != nil {
		appLogger.Fatal("PostgresSQL ping failed: %v", zap.Error(err))
	}

	// สั่งให้ GORM ตรวจสอบและสร้างตาราง "transactions" บน Supabase อัตโนมัติ
	appLogger.Info("⏳ Running Database Auto Migration...")
	err = db.AutoMigrate(
		&domain.Category{},
		&domain.Account{},
		&domain.Transaction{},
	) // ปรับให้ตรงกับชื่อ Struct ตาราง
	if err != nil {
		appLogger.Fatal("❌ Database Migration Failed: %v", zap.Error(err))
	}

	if err := EnsureTransactionIndexes(db); err != nil {
		appLogger.Fatal("❌ Database Index Migration Failed: %v", zap.Error(err))
	}

	appLogger.Info("✅ Database Migration Completed Successfully!")
	appLogger.Info("PostgresSQL database connection established cleanly via Config Struct")

	return db
}

const createTransactionLocalImageNameUniqueIndexSQL = `
CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_local_image_name_unique
ON transactions (local_image_name)
WHERE local_image_name IS NOT NULL AND local_image_name <> '';
`

// EnsureTransactionIndexes creates partial unique indexes that GORM AutoMigrate cannot express declaratively.
func EnsureTransactionIndexes(db *gorm.DB) error {
	return db.Exec(createTransactionLocalImageNameUniqueIndexSQL).Error
}

//go:embed init_categories.sql
var initCategoriesSQL string

// SeedCategories ทำหน้าที่อ่านไฟล์ SQL และ Execute เข้า Database แบบ atomic transaction
func SeedCategories(ctx context.Context, db *gorm.DB, appLogger logger.Logger) error {
	if err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Exec(initCategoriesSQL).Error
	}); err != nil {
		return err
	}

	appLogger.Info("Successfully seeded categories data!")
	return nil
}

//go:embed init_accounts.sql
var initAccountsSQL string

// SeedAccounts เติมข้อมูลบัญชีเริ่มต้นเฉพาะเมื่อตาราง accounts ยังว่างอยู่ (COUNT(*) == 0)
// เพื่อไม่ให้เขียนทับ matching_keywords หรือสร้างบัญชีเริ่มต้นซ้ำกลับมาเมื่อ user แก้ไข/ลบเองในแอป
func SeedAccounts(ctx context.Context, db *gorm.DB, appLogger logger.Logger) error {
	var count int64
	if err := db.WithContext(ctx).Model(&domain.Account{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		appLogger.Info("Skipping accounts seed: accounts table already populated",
			zap.Int64("existing_accounts", count),
		)
		return nil
	}

	if err := db.WithContext(ctx).Exec(initAccountsSQL).Error; err != nil {
		return err
	}

	appLogger.Info("Successfully seeded accounts data!")
	return nil
}
