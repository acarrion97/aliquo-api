package request

import "testing"

func TestAlbumInsertRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		request AlbumInsertRequest
		wantErr bool
	}{
		{name: "valid", request: AlbumInsertRequest{Title: "Blue Train", Price: floatPointer(0), ArtistID: "1"}},
		{name: "missing title", request: AlbumInsertRequest{Price: floatPointer(12), ArtistID: "1"}, wantErr: true},
		{name: "missing price", request: AlbumInsertRequest{Title: "Blue Train", ArtistID: "1"}, wantErr: true},
		{name: "negative price", request: AlbumInsertRequest{Title: "Blue Train", Price: floatPointer(-1), ArtistID: "1"}, wantErr: true},
		{name: "missing artist", request: AlbumInsertRequest{Title: "Blue Train", Price: floatPointer(12)}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %t", err, test.wantErr)
			}
		})
	}
}

func TestAlbumUpdateRequestValidation(t *testing.T) {
	if err := (AlbumUpdateRequest{Title: "Jeru", Price: floatPointer(17.99), ArtistID: "2"}).Validate(); err != nil {
		t.Fatalf("expected valid update request, got %v", err)
	}
	if err := (AlbumUpdateRequest{Title: " ", Price: floatPointer(17.99), ArtistID: "2"}).Validate(); err == nil {
		t.Fatal("expected blank title to be rejected")
	}
}

func floatPointer(value float64) *float64 {
	return &value
}
