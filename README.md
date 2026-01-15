# Go Product Management App

A simple web application built with Go using MVC architecture to manage
Products and Categories.

This project was initially based on a tutorial, then broken down and refactored
to understand the flow of request handling, database interaction, and separation
of concerns in Go.

This project is purely for learning purposes.
During development, I wrote personal notes and breakdowns to better understand
each concept. The notes are available here:

📘 Learning Notes: https://www.notion.so/GOLANG-CRUD-2e93a40147f78076a09dcd2a106083eb

## 📁 Project Structure

config/ # Database connection
entities/ # Entity structs (table representation)
models/ # Database queries (CRUD)
controllers/ # Request & response handling
views/ # HTML templates
main.go # Application entry point


## 🚀 Features
- Category CRUD
- Product CRUD
- Server-side rendered HTML
- MySQL database
- MVC architecture

## 🛠 Tech Stack
- Go (net/http)
- MySQL
- HTML Templates
- database/sql
- go-sql-driver/mysql

## 🗄 Database Setup

Database and tables are created manually using phpMyAdmin.

### Tables
- `categories`
- `products`

## ⚙️ How to Run

1. Clone repository
```bash
git clone https://github.com/maulinasabrina/go-product-app.git
```

Setup environment variables

```bash
cp .env.example .env
```

Configure database credentials in .env

Run application

```bash
go run main.go
```

Open browser

```bash
http://localhost:8080
``` 

📌 Notes
This project focuses on understanding MVC architecture in Go and handling
CRUD operations without using a framework.