package database

import (
	"fmt"
	"log"

	"Task3/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() error {

	user := "root"
	password := "*********"
	dbname := "virastyclone"

	dsn := fmt.Sprintf("%s:%s@tcp(127.0.0.1:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local", user, password, dbname)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	if err := DB.AutoMigrate(&models.Post{}); err != nil {
		return err
	}

	log.Println("Connection to the database was successful.")
	return nil
}
