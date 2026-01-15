package main

import (
	"go-web-native/config"
	"go-web-native/controllers"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	// 1. Konek Database dan env
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	// Connect to Database
	config.ConnectDatabase()

	// 2. Routing Homepage
	http.HandleFunc("/", controllers.Index) // Asumsi ada homecontroller

	// 3. Routing Categories
	http.HandleFunc("/categories", controllers.Index)
	http.HandleFunc("/categories/add", controllers.Add)
	http.HandleFunc("/categories/edit", controllers.Edit)
	http.HandleFunc("/categories/delete", controllers.Delete)

	// 4. Routing Products
	http.HandleFunc("/products", controllers.IndexProduct)
	http.HandleFunc("/products/add", controllers.AddProduct)
	http.HandleFunc("/products/edit", controllers.EditProduct)
	http.HandleFunc("/products/delete", controllers.DeleteProduct)




	// 5. Jalankan Server
	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)
}