package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/henvisi-1994/api-golang/internal/api"
	"github.com/henvisi-1994/api-golang/internal/resource"
)

const albumTestDriverName = "album-api-test"

var registerAlbumTestDriver sync.Once

type albumTestDriver struct{}

func (albumTestDriver) Open(string) (driver.Conn, error) {
	return albumTestConn{}, nil
}

type albumTestConn struct{}

func (albumTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepared statements are not supported")
}

func (albumTestConn) Close() error {
	return nil
}

func (albumTestConn) Begin() (driver.Tx, error) {
	return albumTestTx{}, nil
}

func (albumTestConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return albumTestTx{}, nil
}

func (albumTestConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	return &albumTestRows{rows: [][]driver.Value{
		{"1", "Blue Train", float64(56.99), "1", "John Coltrane"},
		{"2", "Jeru", float64(17.99), "2", "Gerry Mulligan"},
		{"3", "Sarah Vaughan and Clifford Brown", float64(39.99), "3", "Sarah Vaughan"},
	}}, nil
}

type albumTestTx struct{}

func (albumTestTx) Commit() error {
	return nil
}

func (albumTestTx) Rollback() error {
	return nil
}

type albumTestRows struct {
	rows [][]driver.Value
}

func (*albumTestRows) Columns() []string {
	return []string{"id", "title", "price", "artist_id", "artist_name"}
}

func (*albumTestRows) Close() error {
	return nil
}

func (r *albumTestRows) Next(destination []driver.Value) error {
	if len(r.rows) == 0 {
		return io.EOF
	}
	copy(destination, r.rows[0])
	r.rows = r.rows[1:]
	return nil
}

func newTestHandler(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	registerAlbumTestDriver.Do(func() {
		sql.Register(albumTestDriverName, albumTestDriver{})
	})
	db, err := sql.Open(albumTestDriverName, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return api.NewRouter(logger, db)
}

func doRequest(t *testing.T, handler http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		payload = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, payload)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	return rec
}

func TestHealth(t *testing.T) {
	rec := doRequest(t, newTestHandler(t), http.MethodGet, "/healthz", nil)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	var response map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response["status"] != "ok" {
		t.Fatalf("expected status ok, got %q", response["status"])
	}
}

func TestListAlbumsIncludesArtistNames(t *testing.T) {
	rec := doRequest(t, newTestHandler(t), http.MethodGet, "/api/v1/albums", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
	}

	var response struct {
		Data []resource.AlbumResource `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode albums response: %v", err)
	}

	if len(response.Data) != 3 {
		t.Fatalf("expected 3 albums, got %d", len(response.Data))
	}
	if response.Data[0].Title != "Blue Train" || response.Data[0].Artist.Name != "John Coltrane" {
		t.Errorf("unexpected first album and artist: %+v", response.Data[0])
	}
}

func TestCreateAlbumValidation(t *testing.T) {
	tests := []struct {
		name string
		body map[string]any
	}{
		{name: "missing title", body: map[string]any{"price": 12.5, "artist_id": "1"}},
		{name: "missing price", body: map[string]any{"title": "Blue Train", "artist_id": "1"}},
		{name: "negative price", body: map[string]any{"title": "Blue Train", "price": -1.0, "artist_id": "1"}},
		{name: "missing artist", body: map[string]any{"title": "Blue Train", "price": 12.5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := doRequest(t, newTestHandler(t), http.MethodPost, "/api/v1/albums", tt.body)
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("expected status %d, got %d: %s", http.StatusUnprocessableEntity, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestCreateAlbumInvalidPayload(t *testing.T) {
	rec := doRequest(t, newTestHandler(t), http.MethodPost, "/api/v1/albums", map[string]any{
		"title":  "Blue Train",
		"price":  56.99,
		"artist": "unknown field",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d: %s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestUnknownRoute(t *testing.T) {
	rec := doRequest(t, newTestHandler(t), http.MethodGet, "/does-not-exist", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}
