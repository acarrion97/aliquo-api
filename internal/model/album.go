package model

type Album struct {
	Base
	Title    string  `json:"title"`
	Price    float64 `json:"price"`
	ArtistID string  `json:"artist_id"`
}
