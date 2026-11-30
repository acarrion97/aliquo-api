package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/henvisi-1994/api-golang/internal/request"
	"github.com/henvisi-1994/api-golang/internal/resource"
	"github.com/henvisi-1994/api-golang/internal/store/orm"
	"github.com/henvisi-1994/api-golang/internal/version"
)

type handlers struct {
	logger *slog.Logger
	db     *sql.DB
}

func newHandlers(logger *slog.Logger, db *sql.DB) *handlers {
	return &handlers{logger: logger, db: db}
}

func (h *handlers) root(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{
		"name":    "api-golang",
		"version": version.Version,
		"docs":    "/api/v1",
	})
}

func (h *handlers) health(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handlers) version(c *gin.Context) {
	writeJSON(c, http.StatusOK, map[string]string{
		"version":  version.Version,
		"commit":   version.Commit,
		"built_at": version.BuiltAt,
	})
}

// listAlbums responds with the list of all albums as JSON.
func (h *handlers) listAlbums(c *gin.Context) {
	albums := make([]resource.AlbumResource, 0)
	err := orm.New(h.db).
		From("albums").
		Select(
			"albums.id AS id",
			"albums.title AS title",
			"albums.price AS price",
			"artists.id AS artist_id",
			"artists.name AS artist_name",
		).
		InnerJoin("artists", "artists.id", "albums.artist_id").
		Order("albums.id", true).
		All(c.Request.Context(), func(rows *sql.Rows) error {
			for rows.Next() {
				var album resource.AlbumResource
				if err := rows.Scan(
					&album.ID,
					&album.Title,
					&album.Price,
					&album.Artist.ID,
					&album.Artist.Name,
				); err != nil {
					return err
				}
				albums = append(albums, album)
			}
			return rows.Err()
		})
	if err != nil {
		h.logger.Error("list albums", "err", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "failed to retrieve albums")
		return
	}

	writeJSON(c, http.StatusOK, map[string]any{"data": albums})
}

func (h *handlers) getAlbum(c *gin.Context) {
	album, err := h.findAlbum(c, c.Param("id"))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusNotFound, "not_found", "album not found")
			return
		}
		h.logger.Error("get album", "err", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "failed to retrieve album")
		return
	}
	writeJSON(c, http.StatusOK, album)
}

func (h *handlers) createAlbum(c *gin.Context) {
	var input request.AlbumInsertRequest
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if err := input.Validate(); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", err.Error())
		return
	}

	values := map[string]any{
		"title":     strings.TrimSpace(input.Title),
		"price":     *input.Price,
		"artist_id": strings.TrimSpace(input.ArtistID),
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		var err error
		id, err = newAlbumID()
		if err != nil {
			h.logger.Error("generate album id", "err", err)
			writeError(c, http.StatusInternalServerError, "internal_error", "failed to create album")
			return
		}
	}
	values["id"] = id
	if _, err := orm.New(h.db).From("albums").Insert(c.Request.Context(), values); err != nil {
		h.writeAlbumWriteError(c, "create album", err)
		return
	}

	album, err := h.findAlbum(c, id)
	if err != nil {
		h.logger.Error("get created album", "err", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "album created but could not retrieve it")
		return
	}
	c.Header("Location", "/api/v1/albums/"+album.ID)
	writeJSON(c, http.StatusCreated, album)
}

func (h *handlers) updateAlbum(c *gin.Context) {
	var input request.AlbumUpdateRequest
	if err := decodeJSON(c, &input); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	if err := input.Validate(); err != nil {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", err.Error())
		return
	}

	affected, err := orm.New(h.db).From("albums").Eq("id", c.Param("id")).Update(
		c.Request.Context(),
		map[string]any{
			"title":     strings.TrimSpace(input.Title),
			"price":     *input.Price,
			"artist_id": strings.TrimSpace(input.ArtistID),
		},
	)
	if err != nil {
		h.writeAlbumWriteError(c, "update album", err)
		return
	}
	if affected == 0 {
		writeError(c, http.StatusNotFound, "not_found", "album not found")
		return
	}

	album, err := h.findAlbum(c, c.Param("id"))
	if err != nil {
		h.logger.Error("get updated album", "err", err)
		writeError(c, http.StatusInternalServerError, "internal_error", "album updated but could not retrieve it")
		return
	}
	writeJSON(c, http.StatusOK, album)
}

func (h *handlers) deleteAlbum(c *gin.Context) {
	affected, err := orm.New(h.db).From("albums").Eq("id", c.Param("id")).Delete(c.Request.Context())
	if err != nil {
		h.writeAlbumWriteError(c, "delete album", err)
		return
	}
	if affected == 0 {
		writeError(c, http.StatusNotFound, "not_found", "album not found")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *handlers) findAlbum(c *gin.Context, id string) (resource.AlbumResource, error) {
	var album resource.AlbumResource
	err := orm.New(h.db).
		From("albums").
		Select(
			"albums.id AS id",
			"albums.title AS title",
			"albums.price AS price",
			"artists.id AS artist_id",
			"artists.name AS artist_name",
		).
		InnerJoin("artists", "artists.id", "albums.artist_id").
		Eq("albums.id", id).
		All(c.Request.Context(), func(rows *sql.Rows) error {
			if !rows.Next() {
				if err := rows.Err(); err != nil {
					return err
				}
				return sql.ErrNoRows
			}
			return rows.Scan(&album.ID, &album.Title, &album.Price, &album.Artist.ID, &album.Artist.Name)
		})
	return album, err
}

func newAlbumID() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	id[6] = (id[6] & 0x0f) | 0x40
	id[8] = (id[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(id[:])
	return encoded[:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:], nil
}

func (h *handlers) writeAlbumWriteError(c *gin.Context, operation string, err error) {
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			writeError(c, http.StatusConflict, "conflict", "album already exists")
			return
		case "23503":
			writeError(c, http.StatusBadRequest, "validation_error", "artist_id does not exist")
			return
		}
	}
	h.logger.Error(operation, "err", err)
	writeError(c, http.StatusInternalServerError, "internal_error", "failed to "+operation)
}
