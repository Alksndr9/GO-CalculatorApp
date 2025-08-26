package db

import (
	"fmt"

	"gitgub.com/Alksndr9/GO-CalculatorApp/config"
	"gitgub.com/Alksndr9/GO-CalculatorApp/internal/domain/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(cfg *config.Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		cfg.PG.Host,
		cfg.PG.User,
		cfg.PG.Password,
		cfg.PG.Database,
		cfg.PG.Port,
	)

	var err error

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("Could not connect to database: %w", err)
	}

	if err := db.AutoMigrate(&entity.Calculation{}); err != nil {
		return nil, fmt.Errorf("Could not migrate: %w", err)
	}

	return db, nil
}
