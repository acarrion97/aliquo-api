package orm

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"reflect"
	"sync"
	"testing"
)

const writeTestDriverName = "orm-write-test"

var (
	registerWriteTestDriver sync.Once
	writeTestMu             sync.Mutex
	lastWriteStatement      string
	lastWriteArgs           []driver.NamedValue
)

type writeTestDriver struct{}

func (writeTestDriver) Open(string) (driver.Conn, error) {
	return writeTestConn{}, nil
}

type writeTestConn struct{}

func (writeTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepared statements are not supported")
}

func (writeTestConn) Close() error {
	return nil
}

func (writeTestConn) Begin() (driver.Tx, error) {
	return writeTestTx{}, nil
}

func (writeTestConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return writeTestTx{}, nil
}

func (writeTestConn) ExecContext(_ context.Context, statement string, args []driver.NamedValue) (driver.Result, error) {
	writeTestMu.Lock()
	defer writeTestMu.Unlock()
	lastWriteStatement = statement
	lastWriteArgs = append([]driver.NamedValue(nil), args...)
	return driver.RowsAffected(1), nil
}

type writeTestTx struct{}

func (writeTestTx) Commit() error {
	return nil
}

func (writeTestTx) Rollback() error {
	return nil
}

func openWriteTestDB(t *testing.T) *sql.DB {
	t.Helper()
	registerWriteTestDriver.Do(func() {
		sql.Register(writeTestDriverName, writeTestDriver{})
	})
	db, err := sql.Open(writeTestDriverName, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestInsertBuildsParameterizedStatement(t *testing.T) {
	db := openWriteTestDB(t)
	affected, err := New(db).From("albums").Insert(context.Background(), map[string]any{
		"title":     "Blue Train",
		"artist_id": "1",
		"price":     56.99,
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	if affected != 1 {
		t.Fatalf("expected 1 affected row, got %d", affected)
	}
	assertWriteCall(t,
		"INSERT INTO albums (artist_id, price, title) VALUES ($1, $2, $3)",
		[]driver.NamedValue{{Ordinal: 1, Value: "1"}, {Ordinal: 2, Value: 56.99}, {Ordinal: 3, Value: "Blue Train"}},
	)
}

func TestUpdateAndDeleteRequireFilters(t *testing.T) {
	db := openWriteTestDB(t)

	if _, err := New(db).From("albums").Update(context.Background(), map[string]any{"title": "updated"}); err == nil {
		t.Fatal("expected update without a filter to fail")
	}
	if _, err := New(db).From("albums").Delete(context.Background()); err == nil {
		t.Fatal("expected delete without a filter to fail")
	}
}

func TestUpdateAndDeleteBuildParameterizedStatements(t *testing.T) {
	db := openWriteTestDB(t)
	affected, err := New(db).From("albums").Eq("id", "album-1").Update(context.Background(), map[string]any{
		"title": "Updated",
		"price": 25.0,
	})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if affected != 1 {
		t.Fatalf("expected 1 affected row, got %d", affected)
	}
	assertWriteCall(t,
		"UPDATE albums SET price = $1, title = $2 WHERE id = $3",
		[]driver.NamedValue{{Ordinal: 1, Value: 25.0}, {Ordinal: 2, Value: "Updated"}, {Ordinal: 3, Value: "album-1"}},
	)

	affected, err = New(db).From("albums").Eq("id", "album-1").Delete(context.Background())
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	if affected != 1 {
		t.Fatalf("expected 1 affected row, got %d", affected)
	}
	assertWriteCall(t,
		"DELETE FROM albums WHERE id = $1",
		[]driver.NamedValue{{Ordinal: 1, Value: "album-1"}},
	)
}

func TestInsertRejectsInvalidColumn(t *testing.T) {
	db := openWriteTestDB(t)
	if _, err := New(db).From("albums").Insert(context.Background(), map[string]any{
		"title) VALUES (NULL); DELETE FROM albums --": "invalid",
	}); err == nil {
		t.Fatal("expected invalid column to be rejected")
	}
}

func assertWriteCall(t *testing.T, wantStatement string, wantArgs []driver.NamedValue) {
	t.Helper()
	writeTestMu.Lock()
	gotStatement := lastWriteStatement
	gotArgs := append([]driver.NamedValue(nil), lastWriteArgs...)
	writeTestMu.Unlock()
	if gotStatement != wantStatement {
		t.Errorf("unexpected statement:\n got: %s\nwant: %s", gotStatement, wantStatement)
	}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Errorf("unexpected args: got %#v, want %#v", gotArgs, wantArgs)
	}
}
