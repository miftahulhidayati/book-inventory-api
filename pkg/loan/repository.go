package loan

import (
	"book_inventory_api/pkg/entities"
	"context"
	"time"

	"gorm.io/gorm"
)

type LoanRepository interface {
	Save(ctx context.Context, loan entities.Loan) (entities.Loan, error)
	FindByID(ctx context.Context, id uint) (entities.Loan, error)
	FindAll(ctx context.Context) ([]entities.Loan, error)
}

// PostgreSQLRepository implements LoanRepository using PostgreSQL
type PostgreSQLRepository struct {
	db *gorm.DB
}

func NewPostgreSQLRepository(db *gorm.DB) LoanRepository {
	return &PostgreSQLRepository{db: db}
}

func (r *PostgreSQLRepository) Save(ctx context.Context, loan entities.Loan) (entities.Loan, error) {
	loan.LoanDate = time.Now()
	loan.ReturnDate = loan.LoanDate.AddDate(0, 0, 7) // 7 hari kemudian

	if err := r.db.WithContext(ctx).Create(&loan).Error; err != nil {
		return entities.Loan{}, err
	}

	// Load the book relation
	if err := r.db.WithContext(ctx).Preload("Book").First(&loan, loan.ID).Error; err != nil {
		return entities.Loan{}, err
	}

	return loan, nil
}

func (r *PostgreSQLRepository) FindByID(ctx context.Context, id uint) (entities.Loan, error) {
	var loan entities.Loan
	if err := r.db.WithContext(ctx).Preload("Book").First(&loan, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return entities.Loan{}, gorm.ErrRecordNotFound
		}
		return entities.Loan{}, err
	}
	return loan, nil
}

func (r *PostgreSQLRepository) FindAll(ctx context.Context) ([]entities.Loan, error) {
	var loans []entities.Loan
	if err := r.db.WithContext(ctx).Preload("Book").Find(&loans).Error; err != nil {
		return nil, err
	}
	return loans, nil
}