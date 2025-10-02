package book

import (
	"book_inventory_api/pkg/entities"
	"context"

	"gorm.io/gorm"
)

type BookRepository interface {
	Save(ctx context.Context, book entities.Book) (entities.Book, error)
	FindByID(ctx context.Context, id uint) (entities.Book, error)
	FindAll(ctx context.Context) ([]entities.Book, error)
}

// PostgreSQLRepository implements BookRepository using PostgreSQL
type PostgreSQLRepository struct {
	db *gorm.DB
}

func NewPostgreSQLRepository(db *gorm.DB) BookRepository {
	return &PostgreSQLRepository{db: db}
}

func (r *PostgreSQLRepository) Save(ctx context.Context, book entities.Book) (entities.Book, error) {
	if err := r.db.WithContext(ctx).Create(&book).Error; err != nil {
		return entities.Book{}, err
	}
	return book, nil
}

func (r *PostgreSQLRepository) FindByID(ctx context.Context, id uint) (entities.Book, error) {
	var book entities.Book
	if err := r.db.WithContext(ctx).First(&book, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return entities.Book{}, gorm.ErrRecordNotFound
		}
		return entities.Book{}, err
	}
	return book, nil
}

func (r *PostgreSQLRepository) FindAll(ctx context.Context) ([]entities.Book, error) {
	var books []entities.Book
	if err := r.db.WithContext(ctx).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}