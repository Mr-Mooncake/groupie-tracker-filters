package pkg

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const BaseURL = "https://groupietrackers.herokuapp.com/api"

func FetchArtist() ([]Artist, error) {
	resp, err := http.Get(BaseURL + "/artists")
	if err != nil {
		return nil, fmt.Errorf("failed to fetch artists: %v", err)
	}
	defer resp.Body.Close()

	var artists []Artist
	if err := json.NewDecoder(resp.Body).Decode(&artists); err != nil {
		return nil, fmt.Errorf("failed to decode artists: %v", err)
	}
	return artists, nil
}

func FetchArtistByID(id int) (ArtistData, error) {
	artists, err := FetchArtist()
	if err != nil {
		return ArtistData{}, err
	}

	var targetArtist Artist
	found := false
	for _, a := range artists {
		if a.ID == id {
			targetArtist = a
			found = true
			break
		}
	}

	if !found {
		return ArtistData{}, fmt.Errorf("artist not found")
	}

	resp, err := http.Get(fmt.Sprintf("%s/relation/%d", BaseURL, id))
	if err != nil {
		return ArtistData{Artist: targetArtist}, nil
	}
	defer resp.Body.Close()

	var rel Relation
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return ArtistData{Artist: targetArtist}, nil
	}

	return ArtistData{
		Artist:    targetArtist,
		Relations: rel.DatesLocations,
	}, nil
}
