package resource

import "github.com/henvisi-1994/api-golang/internal/model"

type AlbumResource struct {
	ID     string         `json:"id"`
	Title  string         `json:"title"`
	Price  float64        `json:"price"`
	Artist ArtistResource `json:"artist"`
}

type ArtistResource struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewAlbumResource(album model.Album, artist model.Artist) AlbumResource {
	return AlbumResource{
		ID:    album.ID,
		Title: album.Title,
		Price: album.Price,
		Artist: ArtistResource{
			ID:   artist.ID,
			Name: artist.Name,
		},
	}
}
