package request

import (
	"errors"
	"strings"
)

type AlbumInsertRequest struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Price    *float64 `json:"price"`
	ArtistID string   `json:"artist_id"`
}

func (r AlbumInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateAlbumFields(r.Title, r.Price, r.ArtistID)
}

type AlbumUpdateRequest struct {
	Title    string   `json:"title"`
	Price    *float64 `json:"price"`
	ArtistID string   `json:"artist_id"`
}

func (r AlbumUpdateRequest) Validate() error {
	return validateAlbumFields(r.Title, r.Price, r.ArtistID)
}

func validateAlbumFields(title string, price *float64, artistID string) error {
	if strings.TrimSpace(title) == "" {
		return errors.New("title is required")
	}
	if price == nil {
		return errors.New("price is required")
	}
	if *price < 0 {
		return errors.New("price must not be negative")
	}
	if strings.TrimSpace(artistID) == "" {
		return errors.New("artist_id is required")
	}
	return nil
}
