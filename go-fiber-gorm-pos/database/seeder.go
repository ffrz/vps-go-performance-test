package database

import (
	"fmt"
	"log"
)

// SeedProducts akan memasukkan 1000 produk palsu ke database
func SeedProducts() {
	// 1. Cek apakah data sudah ada
	var count int64
	DB.Model(&Product{}).Count(&count)

	if count >= 1000 {
		fmt.Println("Database sudah memiliki 1000+ produk. Seeding dilewati.")
		return
	}

	fmt.Println("Memulai seeding 1000 produk...")

	// 2. Loop untuk membuat 1000 data
	products := make([]Product, 0, 1000)
	for i := 1; i <= 1000; i++ {
		products = append(products, Product{
			Name:  fmt.Sprintf("Product Seeder %d", i),
			SKU:   fmt.Sprintf("SKU-%04d", i),
			Price: float64(10000 + i*100), // Harga unik
			Stock: 50 + (i % 50),
		})
	}

	// 3. Masukkan semua data secara batch menggunakan GORM
	// Perintah ini lebih cepat daripada memasukkan satu per satu
	result := DB.CreateInBatches(products, 100) // Masukkan 100 data per batch

	if result.Error != nil {
		log.Fatalf("Gagal melakukan seeding: %v", result.Error)
	}

	fmt.Printf("Seeding berhasil! Total %d produk ditambahkan.\n", result.RowsAffected)
}
