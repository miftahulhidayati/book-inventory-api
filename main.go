package main

import (
	"context"
	"log"

	"book_inventory_api/api/routes"
	"book_inventory_api/pkg/book"
	"book_inventory_api/pkg/database"
	"book_inventory_api/pkg/entities"
	"book_inventory_api/pkg/loan"

	"github.com/gofiber/fiber/v2"
)

func main() {
	// 1. Inisialisasi Database Configuration
	dbConfig := database.NewDatabaseConfig()

	// 2. Koneksi ke Database PostgreSQL
	db, err := database.InitDatabase(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 3. Inisialisasi Repositori (Persistence Layer)
	bookRepo := book.NewPostgreSQLRepository(db)
	loanRepo := loan.NewPostgreSQLRepository(db)

	// 4. Inisialisasi Use Cases (Application Layer)
	bookService := book.NewService(bookRepo)
	loanService := loan.NewService(loanRepo, bookRepo)

	// 5. Entry point dari aplikasi Fiber (Delivery Layer)
	app := fiber.New()
	api := app.Group("/api") // Semua rute di bawah /api

	// 6. Daftarkan Rute
	routes.BookRoutes(api, bookService)
	routes.LoanRoutes(api, loanService)

	// 7. Menambahkan Data Dummy Awal untuk pengujian (optional)
	initializeDummyData(bookService)

	// 8. Menjalankan server
	log.Println("Server starting on port 8080...")
	log.Fatal(app.Listen(":8080")) // Server berjalan di http://localhost:8080
}

// initializeDummyData membuat beberapa buku agar dapat diuji
func initializeDummyData(s book.BookService) {
	ctx := context.Background()

	// Check if books already exist to avoid duplicates
	books, _ := s.FindAll(ctx)
	if len(books) > 0 {
		log.Println("Books already exist in database, skipping dummy data initialization.")
		return
	}

	log.Println("Initializing dummy data...")
	s.Create(ctx, entities.BookRequest{Title: "Clean Architecture", PubYear: 2017, Author: "Robert C. Martin"})
	s.Create(ctx, entities.BookRequest{Title: "Designing Data-Intensive Applications", PubYear: 2017, Author: "Martin Kleppmann"})
	s.Create(ctx, entities.BookRequest{Title: "Go Programming Language", PubYear: 2015, Author: "Alan Donovan"})

	log.Println("3 Data buku dummy berhasil diinisialisasi.")
}