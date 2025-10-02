package book

import (
	"book_inventory_api/pkg/entities"
	"context"
	"errors"

	"gorm.io/gorm"
)

type BookService interface {
	Create(ctx context.Context, req entities.BookRequest) (entities.Book, error)
	FindByID(ctx context.Context, id uint) (entities.Book, error)
	FindAll(ctx context.Context) ([]entities.Book, error)
}

type service struct {
	repo BookRepository
}

func NewService(repo BookRepository) BookService {
	return &service{repo: repo}
}

func (s *service) Create(ctx context.Context, req entities.BookRequest) (entities.Book, error) {
	if req.Title == "" || req.PubYear == 0 || req.Author == "" {
		return entities.Book{}, errors.New("judul, tahun penerbitan, dan pengarang harus diisi")
	}

	newBook := entities.Book{
		Title:   req.Title,
		PubYear: req.PubYear,
		Author:  req.Author,
	}
	return s.repo.Save(ctx, newBook)
}

func (s *service) FindByID(ctx context.Context, id uint) (entities.Book, error) {
	book, err := s.repo.FindByID(ctx, id)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return entities.Book{}, errors.New("buku tidak ditemukan")
		}
		return entities.Book{}, err
	}
	return book, nil
}

func (s *service) FindAll(ctx context.Context) ([]entities.Book, error) {
	return s.repo.FindAll(ctx)
}