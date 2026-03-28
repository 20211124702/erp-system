package database

import (
	"fmt"

	"erp-backend/pkg/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Init() *gorm.DB {
	host := config.GetString("database.host")
	port := config.GetString("database.port")
	username := config.GetString("database.username")
	password := config.GetString("database.password")
	dbname := config.GetString("database.dbname")
	sslmode := config.GetString("database.sslmode")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, username, password, dbname, sslmode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	return db
}
