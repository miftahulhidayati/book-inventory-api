package handlers

import (
	"book_inventory_api/pkg/entities"
	"book_inventory_api/pkg/loan"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type LoanHandler struct {
	service loan.LoanService
}

func NewLoanHandler(s loan.LoanService) *LoanHandler {
	return &LoanHandler{service: s}
}

// POST /api/loans: Menyimpan Data Peminjaman
func (h *LoanHandler) CreateLoanHandler(c *fiber.Ctx) error {
	var req entities.LoanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	newLoan, err := h.service.Create(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(newLoan)
}

// GET /api/loans/:id: Dengan id Peminjaman
func (h *LoanHandler) GetLoanByIDHandler(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid loan ID"})
	}

	loan, err := h.service.FindByID(c.Context(), uint(id))
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(loan)
}

// GET /api/loans: Semua Data Peminjaman
func (h *LoanHandler) GetAllLoansHandler(c *fiber.Ctx) error {
	loans, err := h.service.FindAll(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(loans)
}