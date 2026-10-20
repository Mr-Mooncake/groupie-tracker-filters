package helpers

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

type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type RelationIndex struct {
	Index []Relation `json:"index"`
}

type ArtistDetail struct {
	Artist    Artist
	Relations map[string][]string
}

type FilterData struct {
	Artists             []Artist
	AllLocations        []string
	CreationMin         int
	CreationMax         int
	SelectedCreationMin int
	SelectedCreationMax int
	AlbumMin            int
	AlbumMax            int
	SelectedAlbumMin    int
	SelectedAlbumMax    int
	MemberCounts        []int           // checkbox options for member count
	SelectedMembers     map[int]bool    // member counts ticked in the URL
	SelectedLocations   map[string]bool // locations ticked in the URL
}

type ErrorData struct {
	StatusCode int
	Message    string
}
