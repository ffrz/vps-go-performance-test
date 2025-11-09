package handler

import (
	"go-fiber-gorm-pos/database" // Import path sesuai go.mod Anda

	"github.com/gofiber/fiber/v2"
)

// GetThousandProducts mengambil 1000 produk dari database
func GetProducts(c *fiber.Ctx) error {
	var products []database.Product

	// Query GORM: Ambil 1000 data
	// .Find(&products) akan otomatis mengeksekusi SELECT * FROM products LIMIT 1000
	result := database.DB.Limit(100).Find(&products)

	if result.Error != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Gagal mengambil data produk",
			"error":   result.Error.Error(),
		})
	}

	// Mengembalikan data sebagai JSON (Fiber akan mengurus marshalling)
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"count":  len(products),
		"data":   products,
	})
}
