package helpers

import (
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
)

// HandleHome answers GET / and GET /filter with filtered artist cards.
func HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/filter" {
		RenderError(w, http.StatusNotFound, "404 Page Not Found")
		return
	}

	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	artists, relations, err := GetData()
	if err != nil {
		log.Printf("Error fetching data: %v", err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	// Fixed slider bounds so every possible year is reachable
	cMin, cMax := MinYear, MaxYear
	aMin, aMax := MinYear, MaxYear
	locSet := make(map[string]bool)

	for _, r := range relations {
		for loc := range r.DatesLocations {
			locSet[FormatLocation(loc)] = true
		}
	}

	var allLocations []string
	for l := range locSet {
		allLocations = append(allLocations, l)
	}
	sort.Strings(allLocations)

	// Extract selected values from query parameters or default to bounds
	sCMin := parseQueryInt(r, "creation_min", cMin)
	sCMax := parseQueryInt(r, "creation_max", cMax)
	sAMin := parseQueryInt(r, "album_min", aMin)
	sAMax := parseQueryInt(r, "album_max", aMax)

	// Keep selections inside the bounds and in the right order
	sCMin, sCMax = clampRange(sCMin, sCMax, cMin, cMax)
	sAMin, sAMax = clampRange(sAMin, sAMax, aMin, aMax)

	var selectedMembers []int
	memberSet := make(map[int]bool)
	for _, mStr := range r.URL.Query()["members"] {
		if val, err := strconv.Atoi(mStr); err == nil {
			selectedMembers = append(selectedMembers, val)
			memberSet[val] = true
		}
	}

	selectedLocations := r.URL.Query()["locations"]
	locationSet := make(map[string]bool)
	for _, l := range selectedLocations {
		locationSet[l] = true
	}

	// Member count options shown as checkboxes (1 to 8)
	var memberCounts []int
	for i := 1; i <= 8; i++ {
		memberCounts = append(memberCounts, i)
	}

	filteredArtists := ApplyFilters(artists, relations, sCMin, sCMax, sAMin, sAMax, selectedMembers, selectedLocations)

	data := FilterData{
		Artists:             filteredArtists,
		AllLocations:        allLocations,
		CreationMin:         cMin,
		CreationMax:         cMax,
		SelectedCreationMin: sCMin,
		SelectedCreationMax: sCMax,
		AlbumMin:            aMin,
		AlbumMax:            aMax,
		SelectedAlbumMin:    sAMin,
		SelectedAlbumMax:    sAMax,
		MemberCounts:        memberCounts,
		SelectedMembers:     memberSet,
		SelectedLocations:   locationSet,
	}

	RenderPage(w, "index.html", data)
}

// Year bounds for the creation date and first album sliders.
const (
	MinYear = 1900
	MaxYear = 2026
)

// clampRange keeps lo/hi within [min, max] and swaps them if reversed.
func clampRange(lo, hi, min, max int) (int, int) {
	if lo < min {
		lo = min
	}
	if hi > max {
		hi = max
	}
	if lo > hi {
		lo, hi = hi, lo
	}
	return lo, hi
}

func parseQueryInt(r *http.Request, key string, defaultVal int) int {
	valStr := r.URL.Query().Get(key)
	if valStr == "" {
		return defaultVal
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultVal
	}
	return val
}

// HandleArtist answers GET /artist?id=...
func HandleArtist(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Missing artist ID")
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		RenderError(w, http.StatusBadRequest, "400 Bad Request: Invalid artist ID")
		return
	}

	artistDetail, err := GetArtistDetail(id)
	if err != nil {
		if errors.Is(err, ErrArtistNotFound) {
			RenderError(w, http.StatusNotFound, fmt.Sprintf("404 Artist with ID %d Not Found", id))
			return
		}
		log.Printf("Error getting artist detail for ID %d: %v", id, err)
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	RenderPage(w, "artist.html", artistDetail)
}

// HandleRandom answers GET /random by redirecting to a random artist page.
func HandleRandom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		RenderError(w, http.StatusMethodNotAllowed, "405 Method Not Allowed")
		return
	}

	artists, _, err := GetData()
	if err != nil || len(artists) == 0 {
		RenderError(w, http.StatusInternalServerError, "500 Internal Server Error")
		return
	}

	randomArtist := artists[rand.Intn(len(artists))]
	http.Redirect(w, r, "/artist?id="+strconv.Itoa(randomArtist.ID), http.StatusSeeOther)
}
