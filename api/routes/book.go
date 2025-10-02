package routes

import (
	"book_inventory_api/api/handlers"
	"book_inventory_api/pkg/book"

	"github.com/gofiber/fiber/v2"
)

func BookRoutes(api fiber.Router, bookService book.BookService) {
	bookHandler := handlers.NewBookHandler(bookService)

	api.Post("/books", bookHandler.CreateBookHandler)
	api.Get("/books", bookHandler.GetAllBooksHandler)
	api.Get("/books/:id", bookHandler.GetBookByIDHandler)

	// PUT dan DELETE diabaikan sesuai permintaan
}