package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	db *gorm.DB
	err error
)

func Connect() *gorm.DB {
	_ = godotenv.Load() 
	user := os.Getenv("DB_USER")
	pwd := os.Getenv("DB_PWD")
	dsn := fmt.Sprintf(
		"host=localhost user=%s password=%s dbname=gorm port=5432 sslmode=disable TimeZone=Asia/Shanghai",
		user,
		pwd,
	)
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic(err)
	}

	return db
}

