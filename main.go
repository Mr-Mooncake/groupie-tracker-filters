package main

import (
	"fmt"
	"log"
	"net/http"

	"groupie-tracker-filters/pkg"
)

func main() {
	// Serve static CSS / JS / Images
	fs := http.FileServer(http.Dir("web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	// Routes
	http.HandleFunc("/", pkg.HandleHome)
	http.HandleFunc("/artist", pkg.HandleArtist)

	fmt.Println("Server running on http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server crash: %v", err)
	}
}
