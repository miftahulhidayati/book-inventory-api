package entities

import "gorm.io/gorm"

// Book merepresentasikan entitas Buku
type Book struct {
	gorm.Model
	Title   string `json:"title" gorm:"not null"`         // Nama/Judul
	PubYear int    `json:"pub_year" gorm:"not null"`      // Tahun Penerbitan
	Author  string `json:"author" gorm:"not null"`        // Nama Pengarang/Penerbit
}

// BookRequest digunakan untuk input data buku
type BookRequest struct {
	Title   string `json:"title"`
	PubYear int    `json:"pub_year"`
	Author  string `json:"author"`
}