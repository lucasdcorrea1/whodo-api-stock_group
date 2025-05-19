package database

import (
	"log"

	"gitlab.com/whodo-projects/saas/whodo-api-stock_group/internal/app"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger" // Importe o pacote logger
)

var db *gorm.DB

func InitDB() {
	dsn := app.GetDSNDatabase()
	var err error

	// Ative o logger para mostrar as queries SQL no console
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // Mostra todas as queries
	})

	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Database connected successfully (local).")
}

func GetDB() *gorm.DB {
	return db
}
