package config

import (
	"fmt"
	"project-management/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "host=localhost user=user password=password dbname=project_management port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Gagal koneksi ke database")
	}

	fmt.Println("Berhasil terhubung dengan database")

	db.AutoMigrate(&models.User{}, &models.Project{}, &models.List{}, &models.Card{})

	DB = db
}
