package config

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/HPNV/maintora_backend/internal/database"
)

var DB *gorm.DB

func ConnectDB() (*gorm.DB, error) {
	var err error

	DB, err = database.ConnectAndMigrate()
	if err != nil {
		return nil, fmt.Errorf("failed to connect and migrate database: %w", err)
	}

	return DB, nil
}
