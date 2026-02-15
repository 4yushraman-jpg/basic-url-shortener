package main

import (
	"log"
	"net/http"
	"url-shortener/database"
	"url-shortener/handlers"
)

func main() {
	database.InitDB()

	http.HandleFunc("POST /shorten", handlers.ShortenRequestHandler)
	http.HandleFunc("GET /{short_code}", handlers.RedirectRequestHandler)

	log.Println("Server is starting on port 8080..")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
