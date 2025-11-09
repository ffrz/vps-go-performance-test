package database

import (
	"fmt"
	"log"
	"os" // Diperlukan untuk membaca environment variable

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// DB adalah instance GORM global
var DB *gorm.DB

// Product adalah model yang akan direlasikan dengan tabel 'products'
type Product struct {
	gorm.Model
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

// ConnectDB akan membuat koneksi ke MySQL/MariaDB
func ConnectDB() {
	// Ambil variabel dari environment (yang akan dimuat dari .env)
	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASSWORD")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// Bangun DSN (Data Source Name)
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName)

	// Buka koneksi database
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		log.Fatalf("Gagal terhubung ke database. DSN: %s | Error: %v", dsn, err)
	}

	fmt.Println("Koneksi database berhasil!")
	DB = db

	// Lakukan migrasi model.
	db.AutoMigrate(&Product{})
}
