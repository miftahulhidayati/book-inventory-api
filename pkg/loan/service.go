package loan

import (
	"book_inventory_api/pkg/book"
	"book_inventory_api/pkg/entities"
	"context"
	"errors"

	"gorm.io/gorm"
)

type LoanService interface {
	Create(ctx context.Context, req entities.LoanRequest) (entities.Loan, error)
	FindByID(ctx context.Context, id uint) (entities.Loan, error)
	FindAll(ctx context.Context) ([]entities.Loan, error)
}

type service struct {
	repo     LoanRepository
	bookRepo book.BookRepository
}

func NewService(repo LoanRepository, bookRepo book.BookRepository) LoanService {
	return &service{
		repo:     repo,
		bookRepo: bookRepo,
	}
}

func (s *service) Create(ctx context.Context, req entities.LoanRequest) (entities.Loan, error) {
	if req.BookID == 0 || req.BorrowerName == "" {
		return entities.Loan{}, errors.New("ID buku dan nama peminjam harus diisi")
	}

	// Validasi apakah buku ada
	_, err := s.bookRepo.FindByID(ctx, req.BookID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return entities.Loan{}, errors.New("buku tidak ditemukan")
		}
		return entities.Loan{}, err
	}

	newLoan := entities.Loan{
		BookID:       req.BookID,
		BorrowerName: req.BorrowerName,
	}
	return s.repo.Save(ctx, newLoan)
}

func (s *service) FindByID(ctx context.Context, id uint) (entities.Loan, error) {
	loan, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return entities.Loan{}, errors.New("data peminjaman tidak ditemukan")
		}
		return entities.Loan{}, err
	}
	return loan, nil
}

func (s *service) FindAll(ctx context.Context) ([]entities.Loan, error) {
	return s.repo.FindAll(ctx)
}