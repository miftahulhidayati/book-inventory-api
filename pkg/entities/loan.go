package entities

import (
	"time"

	"gorm.io/gorm"
)

// Loan merepresentasikan entitas Transaksi Peminjaman
type Loan struct {
	gorm.Model
	BookID       uint      `json:"book_id" gorm:"not null"`                              // Foreign Key ke Book
	Book         Book      `json:"book" gorm:"foreignKey:BookID"`                       // Relasi ke Book
	BorrowerName string    `json:"borrower_name" gorm:"not null"`                       // Nama Peminjam
	LoanDate     time.Time `json:"loan_date" gorm:"not null"`                           // Tanggal Peminjaman
	ReturnDate   time.Time `json:"return_date" gorm:"not null"`                         // Tanggal Pengembalian (LoanDate + 7 hari)
}

// LoanRequest digunakan untuk input data peminjaman
type LoanRequest struct {
	BookID       uint   `json:"book_id"`
	BorrowerName string `json:"borrower_name"`
}