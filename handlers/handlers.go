package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"url-shortener/database"
	"url-shortener/models"
)

func ShortenRequestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}
	defer r.Body.Close()

	var req models.ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "Original URL mustn't be empty", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO urls (original_url) VALUES (?)`
	res, err := database.DB.Exec(query, req.URL)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	id, _ := res.LastInsertId()

	shortCode := ToBase62(uint64(id))

	query = `UPDATE urls SET short_code = ? WHERE id = ?`
	res, err = database.DB.Exec(query, shortCode, id)
	if err != nil {
		http.Error(w, "Error saving short_code to db", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"short_url": "http://localhost:8080/" + shortCode,
	})
}

const alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const base = uint64(len(alphabet))

func ToBase62(id uint64) string {
	if id == 0 {
		return string(alphabet[0])
	}

	var s string = ""
	for id > 0 {
		rem := id % base
		s = string(alphabet[rem]) + s
		id /= base
	}

	return s
}

func RedirectRequestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET allowed", http.StatusMethodNotAllowed)
		return
	}

	shortCode := r.PathValue("short_code")

	var original_url string
	query := `SELECT original_url FROM urls WHERE short_code = ?`
	err := database.DB.QueryRow(query, shortCode).Scan(&original_url)
	if err == sql.ErrNoRows {
		http.Error(w, "Original URL not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, original_url, 302)
}
