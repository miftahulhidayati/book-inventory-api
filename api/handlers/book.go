package handlers

import (
	"book_inventory_api/pkg/book"
	"book_inventory_api/pkg/entities"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type BookHandler struct {
	service book.BookService
}

func NewBookHandler(s book.BookService) *BookHandler {
	return &BookHandler{service: s}
}

// POST /api/books: Menyimpan Buku
func (h *BookHandler) CreateBookHandler(c *fiber.Ctx) error {
	var req entities.BookRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	newBook, err := h.service.Create(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(newBook)
}

// GET /api/books/:id: Dengan id Buku
func (h *BookHandler) GetBookByIDHandler(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid book ID"})
	}

	book, err := h.service.FindByID(c.Context(), uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(book)
}

// GET /api/books: Semua Buku
func (h *BookHandler) GetAllBooksHandler(c *fiber.Ctx) error {
	books, err := h.service.FindAll(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(books)
}