package entities

import "time"

type Product struct {
	Id          int
	Name        string
	CategoryId  int      // Untuk menyimpan ID kategori (Foreign Key)
	Category    Category // Relasi: Untuk menyimpan data detail kategori (Join)
	Stock       int
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}