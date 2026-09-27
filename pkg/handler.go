package pkg

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Helper function to check if an int exists in a slice
func containsInt(slice []int, item int) bool {
	for _, v := range slice {
		if v == item {
			return true
		}
	}
	return false
}

// Helper: Extract year integer from "DD-MM-YYYY" string
func parseAlbumYear(dateStr string) int {
	parts := strings.Split(dateStr, "-")
	if len(parts) == 3 {
		year, err := strconv.Atoi(parts[2])
		if err == nil {
			return year
		}
	}
	return 0
}

func HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	allArtists, err := FetchArtists()
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("Fetch error: %v", err)
		return
	}

	relationsData, _ := FetchRelations()
	relationMap := make(map[int][]string)
	for _, rel := range relationsData.Index {
		var locs []string
		for loc := range rel.DatesLocations {
			locs = append(locs, strings.ToLower(loc))
		}
		relationMap[rel.ID] = locs
	}

	query := r.URL.Query()

	creationMin, _ := strconv.Atoi(query.Get("creation_min"))
	creationMax, _ := strconv.Atoi(query.Get("creation_max"))
	albumMin, _ := strconv.Atoi(query.Get("album_min"))
	albumMax, _ := strconv.Atoi(query.Get("album_max"))
	locationQuery := strings.ToLower(strings.TrimSpace(query.Get("location")))

	var selectedMembers []int
	for _, mStr := range query["members"] {
		if m, err := strconv.Atoi(mStr); err == nil {
			selectedMembers = append(selectedMembers, m)
		}
	}

	filters := FilterOptions{
		CreationMin: creationMin,
		CreationMax: creationMax,
		AlbumMin:    albumMin,
		AlbumMax:    albumMax,
		Members:     selectedMembers,
		Location:    locationQuery,
	}

	var filtered []Artist
	for _, artist := range allArtists {
		if creationMin > 0 && artist.CreationDate < creationMin {
			continue
		}
		if creationMax > 0 && artist.CreationDate > creationMax {
			continue
		}

		albumYear := parseAlbumYear(artist.FirstAlbum)
		if albumMin > 0 && albumYear < albumMin {
			continue
		}
		if albumMax > 0 && albumYear > albumMax {
			continue
		}

		if len(selectedMembers) > 0 {
			matchedMember := false
			memberCount := len(artist.Members)
			for _, count := range selectedMembers {
				if memberCount == count {
					matchedMember = true
					break
				}
			}
			if !matchedMember {
				continue
			}
		}

		if locationQuery != "" {
			artistLocations := relationMap[artist.ID]
			matchedLoc := false
			for _, loc := range artistLocations {
				if strings.Contains(loc, locationQuery) {
					matchedLoc = true
					break
				}
			}
			if !matchedLoc {
				continue
			}
		}

		filtered = append(filtered, artist)
	}

	// Register custom FuncMap before parsing files
	funcMap := template.FuncMap{
		"contains": containsInt,
	}

	tmpl, err := template.New("index.html").Funcs(funcMap).ParseFiles("web/templates/index.html")
	if err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("Template parsing error: %v", err)
		return
	}

	data := IndexData{
		Artists: filtered,
		Filters: filters,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Execution error: %v", err)
	}
}

// HandleArtist handles the detail page for a single artist
func HandleArtist(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "400 Bad Request: Invalid or missing Artist ID", http.StatusBadRequest)
		return
	}

	data, err := FetchArtistByID(id)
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

	if err := tmpl.Execute(w, data); err != nil {
		http.Error(w, "500 Internal Server Error", http.StatusInternalServerError)
		log.Printf("Execution error: %v", err)
	}
}
