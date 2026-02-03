package database

import (
	"fmt"
	"log"
	"time"

	configs "github.com/hr-api/internal/config"
	"github.com/hr-api/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Database struct {
	*gorm.DB
}

func InitDB(cfg *configs.Config) (*Database, error) {
	dsn := generateDSN(cfg.Database)

	log.Printf("Connecting to database: %s@%s:%s/%s",
		cfg.Database.User,
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Name,
	)

	//configuration GORM logger based on enviroment
	gormConfig := &gorm.Config{}
	if cfg.Environment == "development" {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	} else {
		gormConfig.Logger = logger.Default.LogMode(logger.Silent)
	}

	//open connection
	db, err := gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %v", err)
	}

	// Configure connection pool
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %v", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// Test connection
	if err := sqlDB.Ping(); err != nil {
	return nil, fmt.Errorf("failed to ping database: %v", err)
	}


	log.Printf("Database Connect Successfuly")

	return &Database{DB: db}, nil
}

func generateDSN(dbConfig configs.DatabaseConfig) string {
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s  port=%s  sslmode=%s TimeZone=%s search_path=hr",
		dbConfig.Host,
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Name,
		dbConfig.Port,
		dbConfig.SLLMode,
		dbConfig.TimeZone,
	)
}

func GetDB(db *Database) *gorm.DB {
	if db.DB == nil {
		log.Fatal("Database not initialized. Call initDB first")
	}

	return db.DB
}

func CloseDB(db *Database) error {
	if db != nil {
		sqlDB, err := db.DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

func AutoMigrate(db *Database, models ...any) error {
	if db == nil {
		return fmt.Errorf("Database not initialized")
	}

	log.Printf("Running auto migration for %d models...", len(models))

	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("Failed to auto migrate: %v", err)
	}

	log.Printf("Auto Migration completed successfuly")
	return nil
}

func InitAutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.Region{}, // add model region
	)
	if err != nil {
		log.Fatal("Failed to migrate region", err)
	}

	err = db.AutoMigrate(
		&models.Country{},
	)
	if err != nil {
		log.Fatal("Failed to migrate country", err)
	}

}
