package pkg

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const BaseURL = "https://groupietrackers.herokuapp.com/api"

// FetchArtists gets all artists
func FetchArtists() ([]Artist, error) {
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

// FetchRelations gets all relation data
func FetchRelations() (RelationsResponse, error) {
	resp, err := http.Get(BaseURL + "/relation")
	if err != nil {
		return RelationsResponse{}, fmt.Errorf("failed to fetch relations: %v", err)
	}
	defer resp.Body.Close()

	var rels RelationsResponse
	if err := json.NewDecoder(resp.Body).Decode(&rels); err != nil {
		return RelationsResponse{}, fmt.Errorf("failed to decode relations: %v", err)
	}

	return rels, nil
}

// FetchArtistByID gets a single artist by ID along with their relation data
func FetchArtistByID(id int) (ArtistData, error) {
	artists, err := FetchArtists()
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
