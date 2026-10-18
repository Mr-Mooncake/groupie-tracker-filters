package main

import (
	"fmt"
	"groupie-tracker/helpers"
	"log"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("web/static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", helpers.HandleHome)
	http.HandleFunc("/filter", helpers.HandleHome)
	http.HandleFunc("/artist", helpers.HandleArtist)
	http.HandleFunc("/random", helpers.HandleRandom)

	port := ":8080"
	fmt.Printf("🚀 Server running on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
