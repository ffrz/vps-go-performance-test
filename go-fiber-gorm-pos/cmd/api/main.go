package main

import (
	"log"
	"os" // Diperlukan untuk os.Getenv

	"go-fiber-gorm-pos/database"
	"go-fiber-gorm-pos/handler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv" // Package untuk .env
)

func main() {
	// 1. Muat file .env (Harus dilakukan pertama)
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error memuat file .env")
	}

	// 2. Inisialisasi Koneksi Database
	database.ConnectDB()

	// 3. Inisialisasi Aplikasi Fiber
	app := fiber.New()
	app.Use(logger.New())

	// 4. Setup Routes
	setupRoutes(app)

	// 5. Jalankan Server di port dari .env
	appPort := os.Getenv("APP_PORT")
	if appPort == "" {
		appPort = "8081" // Default jika APP_PORT tidak ada di .env
	}
	log.Fatal(app.Listen(":" + appPort))
}

func setupRoutes(app *fiber.App) {
	// Endpoint yang akan kita uji
	app.Get("/api/products/1000", handler.GetProducts)

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Go Fiber GORM POS Service Running!")
	})
}
