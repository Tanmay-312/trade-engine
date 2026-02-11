package database

import (
	"fmt"
	"log"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var PG *gorm.DB

type Trade struct {
	ID        uint   `gorm:"primaryKey"`
	Symbol    string `gorm:"index"`
	Action    string // e.g., "BUY", "SELL"
	Price     float64
	Timestamp time.Time `gorm:"autoCreateTime"`
}

func ConnectPostgres(host, port, user, password, dbname string) error {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbname, port)

	var err error
	PG, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}

	// AutoMigrate
	err = PG.AutoMigrate(&Trade{})
	if err != nil {
		return fmt.Errorf("failed to migrate trade model: %w", err)
	}

	log.Println("Connected to Postgres (NeonDB) and migrated schema")
	return nil
}
