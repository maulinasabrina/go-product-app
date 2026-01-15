package controllers

import (
	"go-web-native/entities"
	"go-web-native/models"
	"html/template"
	"net/http"
	"strconv"
	"time"
)

func IndexProduct(w http.ResponseWriter, r *http.Request) {
	products := models.GetAllProducts()
	data := map[string]interface{}{
		"products": products,
	}

	temp, _ := template.ParseFiles("views/product/index.html")
	temp.Execute(w, data)
}

func AddProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// PENTING: Ambil data kategori untuk ditampilkan di dropdown
		categories := models.GetAll() 
		
		data := map[string]interface{}{
			"categories": categories,
		}

		temp, _ := template.ParseFiles("views/product/create.html")
		temp.Execute(w, data)
	}

	if r.Method == "POST" {
		var product entities.Product

		// Ambil data dari form
		categoryId, _ := strconv.Atoi(r.FormValue("category_id")) // Convert string to int
		stock, _ := strconv.Atoi(r.FormValue("stock"))

		product.Name = r.FormValue("name")
		product.CategoryId = categoryId
		product.Stock = stock
		product.Description = r.FormValue("description")
		product.CreatedAt = time.Now()
		product.UpdatedAt = time.Now()

		if ok := models.CreateProduct(product); ok {
			http.Redirect(w, r, "/products", http.StatusSeeOther)
		}
	}
}

func EditProduct(w http.ResponseWriter, r *http.Request) {
	idString := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		panic(err)
	}

	if r.Method == "GET" {
		product := models.DetailProduct(id)
		categories := models.GetAll() // Ambil semua kategori untuk dropdown

		data := map[string]interface{}{
			"product":    product,
			"categories": categories,
		}

		temp, _ := template.ParseFiles("views/product/edit.html")
		temp.Execute(w, data)
	}

	if r.Method == "POST" {
		var product entities.Product
		
		categoryId, _ := strconv.Atoi(r.FormValue("category_id"))
		stock, _ := strconv.Atoi(r.FormValue("stock"))

		product.Name = r.FormValue("name")
		product.CategoryId = categoryId
		product.Stock = stock
		product.Description = r.FormValue("description")
		product.UpdatedAt = time.Now()

		if ok := models.UpdateProduct(id, product); ok {
			http.Redirect(w, r, "/products", http.StatusSeeOther)
		}
	}
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idString := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idString)
	if err != nil {
		panic(err)
	}

	if err := models.DeleteProduct(id); err == nil {
		http.Redirect(w, r, "/products", http.StatusSeeOther)
	}
}