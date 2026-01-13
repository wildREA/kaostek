package handlers

import (
	"data-access/db"
	"data-access/models"
	securityfallbacks "data-access/security_fallbacks"
	"encoding/json"
	"net/http"
)

// Get all products from vProducts (JSON)
func GetProducts(w http.ResponseWriter, r *http.Request) {
	// Query rows to select all products
	rows, err := db.Query("SELECT product_id, product_name, product_price FROM vProducts;")
	if securityfallbacks.CheckInternalServerStatus(w, err) {
		return
	}

	defer rows.Close() // Close rows after querying

	// Assign products into rows after query scan
	products := []models.Product{}
	for rows.Next() {
		var p models.Product
		if securityfallbacks.ValidateQueryScan(w, rows, p) {
			return
		}
		products = append(products, p)
	}

	// Check server status before sending data
	if securityfallbacks.VerifyRowsQueried(w, rows) {
		return
	}

	// Send data as JSON
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}
