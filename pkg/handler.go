package pkg

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
)

func HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	artists, err := FetchArtist()
	if err != nil {
		http.Error(w, "500 Internal Server Error: Failed to load artists", http.StatusInternalServerError)
		log.Printf("Template error: %v", err)
		return
	}
	tmpl, err := template.ParseFiles("web/templates/index.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error: Template missing", http.StatusInternalServerError)
		log.Printf("Template error: %v", err)
		return
	}

	if err := tmpl.Execute(w, artists); err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("Excution error: %v", err)
	}
}

func HandleArtist(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 0 {
		http.Error(w, "400 Bad Request: Invalid or missing Artist ID", http.StatusBadRequest)
		return
	}

	date, err := FetchArtistByID(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	tmpl, err := template.ParseFiles("web/templates/artist.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("Template error: %v", err)
		return
	}

	if err := tmpl.Execute(w, date); err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("Execution error: %v", err)
	}
}
