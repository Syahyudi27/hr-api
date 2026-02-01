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

type Database struct{
	*gorm.DB
}

func InitDB(cfg *configs.Config) (*Database, error){
	dsn := generateDSN(cfg.Database)

	log.Printf("Connecting to database: %s@%s:%s/%s",
		cfg.Database.User,
		cfg.Database.host,
		cfg.Database.Port,
		cfg.Database.Name,
	)

	//configuration GORM logger based on enviroment
	gormConfig := &gorm.Config{}
	if cfg.Enviroment == "development" {
		gormConfig.Logger = logger.Default.LogMode(logger.Info)
	}else{
		gormConfig.Logger = logger.Default.LogMode(logger.Silent)
	}

	//open connection
	db, err := gorm.Open(postgres.Open(dsn), gorm.Config)
	if err != nil {
		return nil,fmt.Errorf("failed to connect to database: %v",err)
	}

	// Configure connection pool
	sqlDB,err := db.DB()
	if err != nil {
		return nil,fmt.Errorf("failed to get database instance: %v",err)
	}

	log.Printf("Database Connect Successfuly")

	return &Database{DB: db}, nil
}

func generateDSN(dbConfig configs.DatabaseConfig) string{
	return fmt.Sprintf("host=%s user=%s password=%s dbname=%s  port=%s  sslmode=%s TimeZone=%s",
		dbConfig.Host,
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Name,
		dbConfig.Port,
		dbConfig.SLLModel,
		dbConfig.TimeZone,
	)
}

func GetDB(db *Database) *gorm.DB{
	if db.DB == nil{
		log.Fatal("Database not initialized. Call initDB first")
	}

	return db.DB
}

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