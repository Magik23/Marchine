package library

type Source string

const (
	SourceGames     Source = "games"
	SourceArcade    Source = "arcade"
	SourcePlaylists Source = "playlists"
)

// PCMetadata is optional descriptive information for GAMES, not launch state.
type PCMetadata struct {
	CatalogID, Year, Developer, Genre, Mode, Description string
}

type Game struct {
	PCMetadata        *PCMetadata `json:",omitempty"`
	ID                string
	Name              string
	Source            Source
	Year              string
	Manufacturer      string
	Category          string
	RawCategory       string
	RawCategorySource string `json:",omitempty"`
	NonArcade         bool
	Vertical          bool
	ROM               string
	Command           string
	Args              []string
	WorkingDir        string
	CloneOf           string
	Players           int    `json:",omitempty"`
	Orientation       string `json:",omitempty"`
	Video             string `json:",omitempty"`
	Controls          string `json:",omitempty"`
	Emulation         string `json:",omitempty"`
}
