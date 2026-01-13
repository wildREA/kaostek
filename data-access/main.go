package main

import (
	"data-access/db"
	"data-access/handlers"
	"log"
	"net/http"
)

// Establish db connection, define HTTP route, start server on port :8080
func main() {
	db.Connect()
	http.HandleFunc("/products", handlers.GetProducts)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
