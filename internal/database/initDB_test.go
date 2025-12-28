package database

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"genesys/internal/util"

	_ "modernc.org/sqlite"
)

func TestAttemptInitSQLite(t *testing.T) {
	t.Run("FreshFolderCreatesDB", func(t *testing.T) {
		dir := t.TempDir()
		status, err := AttemptInitSQLite(dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status != 0 {
			t.Fatalf("expected status 0, got %d", status)
		}

		dbPath := filepath.Join(dir, "state.db")
		if !util.PathExists(dbPath) {
			t.Fatalf("state.db was not created")
		}
		time.Sleep(50 * time.Millisecond)
	})

	t.Run("AlreadyInitializedDB", func(t *testing.T) {
		dir := t.TempDir()
		_, err := AttemptInitSQLite(dir)
		if err != nil {
			t.Fatalf("setup failed: %v", err)
		}

		status, err := AttemptInitSQLite(dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status != 2 {
			t.Fatalf("expected status 2, got %d", status)
		}

	})

	t.Run("partially initialised database migrates forward", func(t *testing.T) {
		dir := t.TempDir()
		dbPath := filepath.Join(dir, "state.db")
		db, err := sql.Open("sqlite", dbPath)
		if err != nil {
			t.Fatalf("Failed to open temp DB")
		}
		if err := db.Ping(); err != nil {
			t.Fatalf("Failed to ping temp DB")
		}
		defer db.Close()

		_, err = db.Exec(`
					CREATE TABLE IF NOT EXISTS files (
					uuid TEXT PRIMARY KEY,
					name TEXT NOT NULL,
					relative_path TEXT,
					last_modified INTEGER NOT NULL,
					hash TEXT
					);
					
					CREATE TABLE IF NOT EXISTS remotes (
						name TEXT PRIMARY KEY,
						link TEXT NOT NULL
					);
					CREATE TABLE metadata (
						key TEXT PRIMARY KEY,
						value TEXT NOT NULL
					)
				`)
		if err != nil {
			t.Fatalf("able bootstrap failed: %v", err)
		}

		_, err = db.Exec(
			`INSERT INTO metadata(key, value) VALUES ('schema.version', '1')`,
		)

		if err != nil {
			t.Fatalf("failed to insert schema version: %v", err)
		}

		status, err := AttemptInitSQLite(dir)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status != 3 {
			t.Fatalf("expected status 3, got %d", status)
		}
	})

	t.Run("CorruptedFileOverwritten", func(t *testing.T) {
		dir := t.TempDir()
		f, err := os.CreateTemp(dir, "state.db")
		if err != nil {
			t.Fatalf("error creating temporary corrupted database file")
		}
		_, err = f.Write([]byte("corrupted file"))
		if err != nil {
			t.Fatalf("error writing in file")
		}
		f.Close()
		status, err := AttemptInitSQLite(dir)
		if err != nil {
			t.Fatalf("corrupted files, should've been overwritten, it wasn't ")
		}
		if status == 1 {
			t.Fatalf("expected status 0, got %d", status)
		}

	})

	t.Run("MissingFolderReturnsError", func(t *testing.T) {
		dir := t.TempDir()
		nonExistentFolder := filepath.Join(dir, "nonexistentfolder")

		status, err := AttemptInitSQLite(nonExistentFolder) // pass folder, not file
		if err == nil {
			t.Fatalf("expected an error, got nil")
		}
		if status != 1 {
			t.Fatalf("expected status 1, got %d", status)
		}

	})
}
