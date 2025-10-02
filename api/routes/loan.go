package routes

import (
	"book_inventory_api/api/handlers"
	"book_inventory_api/pkg/loan"

	"github.com/gofiber/fiber/v2"
)

func LoanRoutes(api fiber.Router, loanService loan.LoanService) {
	loanHandler := handlers.NewLoanHandler(loanService)

	api.Post("/loans", loanHandler.CreateLoanHandler)
	api.Get("/loans", loanHandler.GetAllLoansHandler)
	api.Get("/loans/:id", loanHandler.GetLoanByIDHandler)

	// PUT dan DELETE diabaikan sesuai permintaan
}