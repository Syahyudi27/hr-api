package database

import (
	"log"
	"time"

	"github.com/hr-api/internal/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func SetupDB() (*gorm.DB, error){
	//1. set data source name db config
	dsn := "host=localhost user=postgres password=12345 dbname=hr_db_test port=5432 sslmode=disable"

	//2. open connection
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	// 2.1 cek jika connction fail
	if err != nil{
		log.Fatal("Failed Connection to database", err)
	}

	// 3. test create schema oe
	//db.Exec("CREATE SCHEMA IF NOT EXISTS OE")

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 3.2 set connection pooling
	// default nya 100 
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Println("Connection to database successfully")

	return db, nil
}

func InitAutoMigrate(db *gorm.DB){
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