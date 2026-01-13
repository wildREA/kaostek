package handlers

import (
	"data-access/db"
	"data-access/models"
	"encoding/json"
	"net/http"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT * FROM vProducts;")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError) // Code 500
		return
	}
	defer rows.Close()

	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		// Implement error handling for Scan operation
		products = append(products, p)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}
