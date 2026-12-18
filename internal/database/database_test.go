package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func open(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestOpenCreatesSchemaAndCards(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "odd name?#.db")
	db := open(t, path)

	rows, err := db.Query(`SELECT track, COUNT(*) FROM cards GROUP BY track`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	got := map[string]int{}
	for rows.Next() {
		var track string
		var n int
		if err := rows.Scan(&track, &n); err != nil {
			t.Fatal(err)
		}
		got[track] = n
	}
	if got["hiragana"] != 46 || got["katakana"] != 46 || got["listening"] != 45 {
		t.Errorf("cards = %v", got)
	}

	var fk int
	var journal string
	if err := db.QueryRow(`PRAGMA foreign_keys`).Scan(&fk); err != nil || fk != 1 {
		t.Errorf("foreign_keys = %d, %v", fk, err)
	}
	if err := db.QueryRow(`PRAGMA journal_mode`).Scan(&journal); err != nil || journal != "wal" {
		t.Errorf("journal_mode = %s, %v", journal, err)
	}
}

func TestReopenKeepsProgress(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kana.db")
	db := open(t, path)
	if _, err := db.Exec(`UPDATE cards SET state = 2, stability = 12.5, last_review_at = 1, due_at = 2, introduced_at = 1 WHERE id = 'hiragana:a'`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	db = open(t, path)
	var stability float64
	if err := db.QueryRow(`SELECT stability FROM cards WHERE id = 'hiragana:a'`).Scan(&stability); err != nil || stability != 12.5 {
		t.Errorf("stability = %v, %v", stability, err)
	}
	var applied int
	if err := db.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&applied); err != nil || applied != 1 {
		t.Errorf("applied migrations = %d, %v", applied, err)
	}
}

func TestForeignKeysAreEnforced(t *testing.T) {
	db := open(t, filepath.Join(t.TempDir(), "kana.db"))
	_, err := db.Exec(`INSERT INTO review_logs (event_id, card_id, outcome, rating, correct, answer, base_version, reviewed_at, received_at,
		state_before, stability_before, difficulty_before, state_after, stability_after, difficulty_after, scheduled_days)
		VALUES ('e', 'hiragana:nope', 'applied', 3, 1, 'x', 0, 1, 1, 0, 0, 0, 1, 1, 1, 0)`)
	if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY") {
		t.Errorf("err = %v, want a foreign key failure", err)
	}
}

func TestFailedMigrationRollsBack(t *testing.T) {
	ctx := context.Background()
	db := open(t, filepath.Join(t.TempDir(), "kana.db"))
	body, _ := migrationFiles.ReadFile("migrations/0001_initial.sql")
	files := fstest.MapFS{
		"0001_initial.sql": {Data: body},
		"0002_broken.sql":  {Data: []byte(`CREATE TABLE half_done (id INTEGER); SELECT * FROM missing_table;`)},
	}
	if err := migrate(ctx, db, files); err == nil || !strings.Contains(err.Error(), "0002_broken") {
		t.Fatalf("err = %v", err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name = 'half_done'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("half_done exists after a failed migration (%d, %v)", n, err)
	}
	// Once fixed, it applies from where it stopped.
	files["0002_broken.sql"] = &fstest.MapFile{Data: []byte(`CREATE TABLE half_done (id INTEGER)`)}
	if err := migrate(ctx, db, files); err != nil {
		t.Fatal(err)
	}
	// An older build must refuse a newer database.
	if err := prepare(ctx, db); err == nil || !strings.Contains(err.Error(), "newer kana") {
		t.Errorf("err = %v, want a version refusal", err)
	}
}

func TestBackup(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	db := open(t, filepath.Join(dir, "kana.db"))
	dest := filepath.Join(dir, "copy.db")
	if err := Backup(ctx, db, dest); err != nil {
		t.Fatal(err)
	}
	if err := Backup(ctx, db, dest); err == nil {
		t.Error("backup must not overwrite an existing file")
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("backup has mode %o; it holds the password hash and must be private", mode)
	}
	open(t, dest)
}
