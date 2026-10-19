package main

import (
	"fmt"
	"groupie-tracker/helpers"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

// findWebDir locates the "web" folder next to the working directory or the
// executable, so the server works no matter where it is started from.
func findWebDir() string {
	candidates := []string{"web"}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "web"))
	}
	for _, dir := range candidates {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}
	return "web"
}

// noCache tells browsers to revalidate static files, so CSS changes show up
// immediately instead of an old cached copy.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func main() {
	webDir := findWebDir()
	helpers.TemplatesDir = filepath.Join(webDir, "templates")

	fs := http.FileServer(http.Dir(filepath.Join(webDir, "static")))
	http.Handle("/static/", noCache(http.StripPrefix("/static/", fs)))

	http.HandleFunc("/", helpers.HandleHome)
	http.HandleFunc("/filter", helpers.HandleHome)
	http.HandleFunc("/artist", helpers.HandleArtist)
	http.HandleFunc("/random", helpers.HandleRandom)

	port := ":8080"
	fmt.Printf("🚀 Server running on http://localhost%s\n", port)
	log.Fatal(http.ListenAndServe(port, nil))
}
