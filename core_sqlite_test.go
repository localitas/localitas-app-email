package email

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mattn/go-sqlite3"
	"github.com/oklog/ulid/v2"
)

// coreSQLite is SQLite as core runs the app's migrations: with gen_ulid(),
// which core registers on every connection.
const coreSQLite = "sqlite3_core"

func init() {
	sql.Register(coreSQLite, &sqlite3.SQLiteDriver{ConnectHook: func(c *sqlite3.SQLiteConn) error {
		return c.RegisterFunc("gen_ulid", func() string { return ulid.Make().String() }, false)
	}})
}

// openCoreSQLite is a new database file opened as core opens the app's.
func openCoreSQLite(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open(coreSQLite, filepath.Join(t.TempDir(), "app.sqlitedb"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// migrateBetween applies the app's migrations from version from up to, not
// including, version to; "" is the first or the last.
func migrateBetween(t *testing.T, db *sql.DB, from, to string) {
	t.Helper()
	files, err := filepath.Glob("_migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		name := filepath.Base(f)
		if name < from || (to != "" && name >= to) {
			continue
		}
		sqlText, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(sqlText)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
}

// rowsOf is each row query returns, its columns joined by |, NULL as \N.
func rowsOf(t *testing.T, db *sql.DB, query string) []string {
	t.Helper()
	rows, err := db.Query(query)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for rows.Next() {
		vals := make([]sql.NullString, len(cols))
		dest := make([]any, len(cols))
		for i := range vals {
			dest[i] = &vals[i]
		}
		if err := rows.Scan(dest...); err != nil {
			t.Fatal(err)
		}
		parts := make([]string, len(vals))
		for i, v := range vals {
			parts[i] = `\N`
			if v.Valid {
				parts[i] = v.String
			}
		}
		out = append(out, strings.Join(parts, "|"))
	}
	return out
}

// stamp is a row's internal ID and the moment it was made.
type stamp struct {
	id        string
	createdAt int64
}

// stamps is table's rows' id and created_at by key, an SQL expression
// naming each row.
func stamps(t *testing.T, db *sql.DB, table, key string) map[string]stamp {
	t.Helper()
	rows, err := db.Query(`SELECT ` + key + `, id, created_at FROM ` + table)
	if err != nil {
		t.Fatalf("%s: %v", table, err)
	}
	defer rows.Close()
	out := map[string]stamp{}
	for rows.Next() {
		var k string
		var s stamp
		if err := rows.Scan(&k, &s.id, &s.createdAt); err != nil {
			t.Fatalf("%s: %v", table, err)
		}
		out[k] = s
	}
	return out
}

// requireStamps fails t unless table holds exactly the rows want names by
// key, each made at the time want gives it and, unless the table is keyed
// by id (whose rows keep the IDs they had), under its own ULID.
func requireStamps(t *testing.T, db *sql.DB, table, key string, want map[string]int64) {
	t.Helper()
	got := stamps(t, db, table, key)
	if len(got) != len(want) {
		t.Fatalf("%s holds %v, want %d rows", table, got, len(want))
	}
	seen := map[string]bool{}
	for k, at := range want {
		s, ok := got[k]
		if !ok {
			t.Fatalf("%s has no row %s: %v", table, k, got)
		}
		if key != "id" {
			requireULID(t, table+" "+k, s.id)
		}
		if seen[s.id] {
			t.Fatalf("%s: id %s taken twice", table, s.id)
		}
		seen[s.id] = true
		if s.createdAt != at {
			t.Errorf("%s row %s made at %d, want %d", table, k, s.createdAt, at)
		}
	}
}

// requireNewRowStamped runs insert, which names neither id (unless the
// table is keyed by id) nor created_at, and fails t unless the row key
// names took a ULID and the time of the insert.
func requireNewRowStamped(t *testing.T, db *sql.DB, table, key, row, insert string) {
	t.Helper()
	before := time.Now().UTC().Unix()
	if _, err := db.Exec(insert); err != nil {
		t.Fatalf("%s: %v", insert, err)
	}
	after := time.Now().UTC().Unix()
	s, ok := stamps(t, db, table, key)[row]
	if !ok {
		t.Fatalf("%s has no row %s after %s", table, row, insert)
	}
	if key != "id" {
		requireULID(t, table+" "+row, s.id)
	}
	if s.createdAt < before || s.createdAt > after {
		t.Fatalf("%s row %s made at %d, want the insert's time %d..%d", table, row, s.createdAt, before, after)
	}
}

func requireULID(t *testing.T, what, id string) {
	t.Helper()
	if _, err := ulid.ParseStrict(strings.ToUpper(id)); err != nil {
		t.Fatalf("%s: id %q is no ULID: %v", what, id, err)
	}
}
