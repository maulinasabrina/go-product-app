package controllers

import (
	"go-web-native/entities"
	"go-web-native/models"
	"html/template"
	"net/http"
	"strconv"
	"time"
)

// Menampilkan halaman list kategori
func Index(w http.ResponseWriter, r *http.Request) {
	categories := models.GetAll()
	data := map[string]interface{}{
		"categories": categories,
	}

	temp, _ := template.ParseFiles("views/category/index.html")
	temp.Execute(w, data)
}

// Menambahkan kategori baru
func Add(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		temp, _ := template.ParseFiles("views/category/create.html")
		temp.Execute(w, nil)
	}

	if r.Method == "POST" {
		var category entities.Category
		category.Name = r.FormValue("name")
		category.CreatedAt = time.Now()
		category.UpdatedAt = time.Now()

		if ok := models.Create(category); ok {
			http.Redirect(w, r, "/categories", http.StatusSeeOther)
		}
	}
}

func Edit(w http.ResponseWriter, r *http.Request) {
    // Ambil ID dari URL query string (misal: /categories/edit?id=1)
    idString := r.URL.Query().Get("id")
    id, err := strconv.Atoi(idString)
    if err != nil {
        panic(err)
    }

    if r.Method == "GET" {
        // Ambil data lama dari model
        category := models.Detail(id)
        data := map[string]interface{}{
            "category": category,
        }

        temp, _ := template.ParseFiles("views/category/edit.html")
        temp.Execute(w, data)
    }

    if r.Method == "POST" {
        var category entities.Category
        category.Name = r.FormValue("name")
        category.UpdatedAt = time.Now()

        if ok := models.Update(id, category); ok {
            http.Redirect(w, r, "/categories", http.StatusSeeOther)
        }
    }
}

func Delete(w http.ResponseWriter, r *http.Request) {
    idString := r.URL.Query().Get("id")
    id, err := strconv.Atoi(idString)
    if err != nil {
        panic(err)
    }

    if err := models.Delete(id); err == nil {
        http.Redirect(w, r, "/categories", http.StatusSeeOther)
    }
}