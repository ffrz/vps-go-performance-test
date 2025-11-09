package main

import (
	"fmt"
	"log"
	"os"

	// Ganti 'go-fiber-gorm-pos' dengan nama module Anda jika berbeda
	"go-fiber-gorm-pos/database"

	"github.com/joho/godotenv"
)

func main() {
	// 1. Muat Environment Variables (.env)
	// Environment variables diperlukan untuk koneksi database
	err := godotenv.Load()
	if err != nil {
		// Log fatal jika file .env tidak ditemukan/gagal dimuat
		log.Fatal("Error memuat file .env. Pastikan file ada di root project.")
	}

	// 2. Ambil Argumen Perintah
	// os.Args[0] adalah nama program (e.g., /tmp/go-build...)
	// os.Args[1] adalah perintah utama (e.g., "seed")
	if len(os.Args) < 2 {
		printUsage()
		return
	}

	command := os.Args[1] // Perintah utama (e.g., "seed", "migrate")

	// 3. Panggil Handler Perintah
	switch command {
	case "seed":
		handleSeedCommand(os.Args[2:])
	case "migrate":
		handleMigrateCommand()
	case "help":
		printUsage()
	default:
		fmt.Printf("Perintah tidak dikenal: %s\n", command)
		printUsage()
	}
}

// =========================================================
// HANDLER PERINTAH
// =========================================================

// handleSeedCommand menangani perintah 'go run cmd/cli/main.go seed [tablename]'
func handleSeedCommand(args []string) {
	fmt.Println("Memulai operasi Seeder...")

	// Koneksi DB harus dilakukan di dalam handler, bukan di main()
	database.ConnectDB()

	// Default: Seed semua
	if len(args) == 0 || args[0] == "all" {
		database.SeedProducts()
		// Tambahkan seeder lain di sini: database.SeedUsers()
		return
	}

	// Seeder spesifik berdasarkan argumen
	tableName := args[0]
	switch tableName {
	case "products":
		database.SeedProducts()
	default:
		fmt.Printf("Seeder tidak ditemukan untuk tabel: %s\n", tableName)
	}
}

// handleMigrateCommand menangani perintah 'go run cmd/cli/main.go migrate'
func handleMigrateCommand() {
	fmt.Println("Memulai operasi Migrasi Otomatis (GORM AutoMigrate)...")
	database.ConnectDB()

	// GORM AutoMigrate akan membuat tabel sesuai model yang didaftarkan
	database.DB.AutoMigrate(&database.Product{})

	fmt.Println("Migrasi (AutoMigrate) selesai.")
}

// Fungsi pembantu untuk mencetak panduan penggunaan
func printUsage() {
	fmt.Println("\nPenggunaan:")
	fmt.Println("  go run cmd/cli/main.go <command> [arguments]")
	fmt.Println("\nPerintah yang Tersedia:")
	fmt.Println("  seed [products]    Melakukan seeding data (default: semua seeder)")
	fmt.Println("  migrate            Melakukan migrasi database menggunakan GORM AutoMigrate")
	fmt.Println("  help               Menampilkan panduan ini")
}

// Pastikan file database/database.go dan database/seeder.go Anda diimport dan diperbarui
