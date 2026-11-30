package orm

import (
	"reflect"
	"strings"
	"testing"
)

func TestQueryBuildsParameterizedSelect(t *testing.T) {
	statement, args, err := New(nil).
		From("albums").
		Select("albums.id AS id", "albums.title AS title").
		InnerJoin("artists", "artists.id", "albums.artist_id").
		Eq("artists.name", "John Coltrane").
		Gt("albums.price", 20).
		Order("albums.title", true).
		Limit(10).
		Offset(5).
		SQL()
	if err != nil {
		t.Fatalf("build query: %v", err)
	}

	wantStatement := "SELECT albums.id AS id, albums.title AS title FROM albums INNER JOIN artists ON artists.id = albums.artist_id WHERE artists.name = $1 AND albums.price > $2 ORDER BY albums.title ASC LIMIT $3 OFFSET $4"
	if statement != wantStatement {
		t.Errorf("unexpected SQL:\n got: %s\nwant: %s", statement, wantStatement)
	}
	if wantArgs := []any{"John Coltrane", 20, 10, 5}; !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("unexpected args: got %#v, want %#v", args, wantArgs)
	}
}

func TestQueryValidatesIdentifiersAndLimits(t *testing.T) {
	tests := []struct {
		name  string
		query *Query
	}{
		{
			name:  "table injection",
			query: New(nil).From("albums; DROP TABLE artists").Select("*"),
		},
		{
			name:  "column injection",
			query: New(nil).From("albums").Select("id FROM artists"),
		},
		{
			name:  "negative limit",
			query: New(nil).From("albums").Select("*").Limit(-1),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, _, err := test.query.SQL(); err == nil {
				t.Fatal("expected query validation error")
			}
		})
	}
}

func TestQuerySupportsNullAndZeroLimit(t *testing.T) {
	statement, args, err := New(nil).
		From("albums").
		Select("id").
		Eq("artist_id", nil).
		Neq("title", nil).
		Limit(0).
		SQL()
	if err != nil {
		t.Fatalf("build query: %v", err)
	}
	if want := "SELECT id FROM albums WHERE artist_id IS NULL AND title IS NOT NULL LIMIT $1"; statement != want {
		t.Errorf("unexpected SQL: got %q, want %q", statement, want)
	}
	if wantArgs := []any{0}; !reflect.DeepEqual(args, wantArgs) {
		t.Errorf("unexpected args: got %#v, want %#v", args, wantArgs)
	}
}

func TestIsSelectOnly(t *testing.T) {
	tests := []struct {
		statement string
		valid     bool
	}{
		{statement: "SELECT id FROM albums", valid: true},
		{statement: "  select id from albums where id = $1  ", valid: true},
		{statement: "UPDATE albums SET title = 'x'", valid: false},
		{statement: "SELECT id FROM albums; DELETE FROM albums", valid: false},
		{statement: "SELECT id FROM albums -- comment", valid: false},
		{statement: "SELECT /* comment */ id FROM albums", valid: false},
	}

	for _, test := range tests {
		t.Run(strings.TrimSpace(test.statement), func(t *testing.T) {
			if got := isSelectOnly(test.statement); got != test.valid {
				t.Errorf("isSelectOnly(%q) = %t, want %t", test.statement, got, test.valid)
			}
		})
	}
}
