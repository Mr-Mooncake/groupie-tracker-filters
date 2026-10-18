package helpers

import (
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"
)

// In-memory cache for artists and relations
var (
	mutex          sync.Mutex
	savedArtists   []Artist
	savedRelations []Relation
	savedAt        time.Time
)

// GetData retrieves artists and relation mappings with a 10-minute cache window.
func GetData() ([]Artist, []Relation, error) {
	mutex.Lock()
	defer mutex.Unlock()

	if savedArtists != nil && time.Since(savedAt) < 10*time.Minute {
		return savedArtists, savedRelations, nil
	}

	artists, err1 := FetchAllArtists()
	var index RelationIndex
	err2 := FetchJSON(APIBaseURL+"/relation", &index)
	if err1 != nil || err2 != nil {
		if savedArtists != nil {
			return savedArtists, savedRelations, nil
		}
		return nil, nil, errors.New("could not load data")
	}

	savedArtists, savedRelations, savedAt = artists, index.Index, time.Now()
	return savedArtists, savedRelations, nil
}

// ExtractFirstAlbumYear parses date strings like "01-01-1995" -> 1995
func ExtractFirstAlbumYear(dateStr string) int {
	parts := strings.Split(dateStr, "-")
	if len(parts) == 3 {
		year, err := strconv.Atoi(parts[2])
		if err == nil {
			return year
		}
	}
	return 0
}

// ApplyFilters checks each artist against creation date range, first album range,
// member count checkboxes, and location checkboxes.
func ApplyFilters(artists []Artist, relations []Relation, cMin, cMax, aMin, aMax int, members []int, locations []string) []Artist {
	relMap := make(map[int][]string)
	for _, r := range relations {
		var locs []string
		for loc := range r.DatesLocations {
			locs = append(locs, FormatLocation(loc))
		}
		relMap[r.ID] = locs
	}

	var filtered []Artist

	for _, a := range artists {
		// 1. Range Filter: Creation Date
		if a.CreationDate < cMin || a.CreationDate > cMax {
			continue
		}

		// 2. Range Filter: First Album Date
		albumYear := ExtractFirstAlbumYear(a.FirstAlbum)
		if albumYear < aMin || albumYear > aMax {
			continue
		}

		// 3. Checkbox Filter: Number of Members
		if len(members) > 0 {
			memberMatch := false
			for _, m := range members {
				if len(a.Members) == m {
					memberMatch = true
					break
				}
			}
			if !memberMatch {
				continue
			}
		}

		// 4. Checkbox Filter: Concert Locations
		if len(locations) > 0 {
			artistLocs := relMap[a.ID]
			locMatch := false
			for _, reqLoc := range locations {
				for _, aLoc := range artistLocs {
					if strings.Contains(strings.ToLower(aLoc), strings.ToLower(reqLoc)) {
						locMatch = true
						break
					}
				}
				if locMatch {
					break
				}
			}
			if !locMatch {
				continue
			}
		}

		filtered = append(filtered, a)
	}

	return filtered
}
