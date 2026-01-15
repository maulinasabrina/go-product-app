package models

import (
	"go-web-native/config"
	"go-web-native/entities"
)

func GetAllProducts() []entities.Product {
	// Query JOIN untuk mengambil nama kategori berdasarkan category_id
	rows, err := config.DB.Query(`
		SELECT 
			products.id, 
			products.name, 
			categories.name as category_name, 
			products.stock, 
			products.description, 
			products.created_at, 
			products.updated_at 
		FROM products
		JOIN categories ON products.category_id = categories.id
	`)

	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var products []entities.Product

	for rows.Next() {
		var product entities.Product
		// Scan data. Perhatikan product.Category.Name
		err := rows.Scan(
			&product.Id, 
			&product.Name, 
			&product.Category.Name, // Masukkan ke struct Category di dalam Product
			&product.Stock, 
			&product.Description, 
			&product.CreatedAt, 
			&product.UpdatedAt,
		)
		if err != nil {
			panic(err)
		}
		products = append(products, product)
	}

	return products
}

func CreateProduct(product entities.Product) bool {
	result, err := config.DB.Exec(`
		INSERT INTO products (name, category_id, stock, description, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?, ?)`,
		product.Name, product.CategoryId, product.Stock, product.Description, product.CreatedAt, product.UpdatedAt,
	)

	if err != nil {
		panic(err)
	}

	id, _ := result.LastInsertId()
	return id > 0
}

// 1. Ambil satu data produk berdasarkan ID (untuk form Edit)
func DetailProduct(id int) entities.Product {
	row := config.DB.QueryRow(`
		SELECT id, name, category_id, stock, description, created_at, updated_at 
		FROM products WHERE id = ?`, id)

	var product entities.Product
	if err := row.Scan(
		&product.Id, &product.Name, &product.CategoryId, 
		&product.Stock, &product.Description, 
		&product.CreatedAt, &product.UpdatedAt); err != nil {
		panic(err)
	}

	return product
}

// 2. Update data produk
func UpdateProduct(id int, product entities.Product) bool {
	query, err := config.DB.Exec(`
		UPDATE products SET 
			name = ?, 
			category_id = ?, 
			stock = ?, 
			description = ?, 
			updated_at = ? 
		WHERE id = ?`,
		product.Name, product.CategoryId, product.Stock, product.Description, product.UpdatedAt, id,
	)

	if err != nil {
		panic(err)
	}

	rowsAffected, _ := query.RowsAffected()
	return rowsAffected > 0
}

// 3. Hapus data produk
func DeleteProduct(id int) error {
	_, err := config.DB.Exec("DELETE FROM products WHERE id = ?", id)
	return err
}