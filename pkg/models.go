package pkg

// Artist represents an individual band/artist from /artists
type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

// Location represents data from /locations
type Location struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

type LocationsResponse struct {
	Index []Location `json:"index"`
}

// Date represents data from /dates
type Date struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type DatesResponse struct {
	Index []Date `json:"index"`
}

// Relation represents data linking dates and locations from /relation
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type RelationsResponse struct {
	Index []Relation `json:"index"`
}

// ArtistData bundles everything needed for the artist details template
type ArtistData struct {
	Artist    Artist
	Locations []string
	Dates     []string
	Relations map[string][]string
}

// FilterOptions holds all parsed values from the filter form
type FilterOptions struct {
	CreationMin int
	CreationMax int
	AlbumMin    int
	AlbumMax    int
	Members     []int
	Location    string
}

// IndexData passes both artists and current filter states to index.html
type IndexData struct {
	Artists []Artist
	Filters FilterOptions
}
