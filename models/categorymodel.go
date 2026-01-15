package models

import (
	"go-web-native/config"
	"go-web-native/entities"
)

// Mengambil semua data kategori
func GetAll() []entities.Category {
	rows, err := config.DB.Query("SELECT * FROM categories")
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var categories []entities.Category

	for rows.Next() {
		var category entities.Category
		// Scan data dari database ke struct
		if err := rows.Scan(&category.Id, &category.Name, &category.CreatedAt, &category.UpdatedAt); err != nil {
			panic(err)
		}
		categories = append(categories, category)
	}

	return categories
}

// Menambah data kategori
func Create(category entities.Category) bool {
	result, err := config.DB.Exec("INSERT INTO categories (name, created_at, updated_at) VALUES (?, ?, ?)",
		category.Name, category.CreatedAt, category.UpdatedAt)
	
	if err != nil {
		panic(err)
	}

	lastInsertId, _ := result.LastInsertId()
	return lastInsertId > 0
}

// 1. Ambil satu data berdasarkan ID untuk ditampilkan di form edit
func Detail(id int) entities.Category {
	row := config.DB.QueryRow("SELECT id, name FROM categories WHERE id = ?", id)

	var category entities.Category
	if err := row.Scan(&category.Id, &category.Name); err != nil {
		panic(err.Error())
	}

	return category
}

// 2. Update data ke database
func Update(id int, category entities.Category) bool {
	query, err := config.DB.Exec("UPDATE categories SET name = ?, updated_at = ? WHERE id = ?", category.Name, category.UpdatedAt, id)
	if err != nil {
		panic(err)
	}

	rowsAffected, _ := query.RowsAffected()
	return rowsAffected > 0
}

func Delete(id int) error {
	_, err := config.DB.Exec("DELETE FROM categories WHERE id = ?", id)
	return err
}