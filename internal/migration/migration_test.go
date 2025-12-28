package migration

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	return db
}

func TestAttemptMigrations(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) *sql.DB
		want    int
		wantErr bool
	}{
		{
			name: "fresh database migrates fully",
			setup: func(t *testing.T) *sql.DB {
				return openTestDB(t)
			},
			want:    0,
			wantErr: false,
		},
		{
			name: "already migrated database returns latest",
			setup: func(t *testing.T) *sql.DB {
				db := openTestDB(t)
				if _, err := AttemptMigrations(db); err != nil {
					t.Fatalf("initial migration failed: %v", err)
				}
				return db
			},
			want:    2,
			wantErr: false,
		},
		{
			name: "partially migrated database migrates forward",
			setup: func(t *testing.T) *sql.DB {
				db := openTestDB(t)

				// bootstrap metadata manually
				_, err := db.Exec(`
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
					t.Fatalf("metadata and table bootstrap failed: %v", err)
				}

				_, err = db.Exec(
					`INSERT INTO metadata(key, value) VALUES ('schema.version', '1')`,
				)

				if err != nil {
					t.Fatalf("failed to insert schema version: %v", err)
				}

				return db
			},
			want:    3,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := tt.setup(t)
			defer db.Close()

			got, err := AttemptMigrations(db)
			if (err != nil) != tt.wantErr {
				t.Fatalf("AttemptMigrations() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("AttemptMigrations() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_checkSchemaVersion(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(t *testing.T) *sql.DB
		want    int
		wantErr bool
	}{
		{
			name: "no schema version returns zero",
			setup: func(t *testing.T) *sql.DB {
				db := openTestDB(t)
				_, err := db.Exec(`
					CREATE TABLE metadata (
						key TEXT PRIMARY KEY,
						value TEXT NOT NULL
					)
				`)
				if err != nil {
					t.Fatalf("failed to create metadata: %v", err)
				}
				return db
			},
			want:    0,
			wantErr: false,
		},
		{
			name: "existing schema version is read correctly",
			setup: func(t *testing.T) *sql.DB {
				db := openTestDB(t)
				_, err := db.Exec(`
					CREATE TABLE metadata (
						key TEXT PRIMARY KEY,
						value TEXT NOT NULL
					);
					INSERT INTO metadata(key, value)
					VALUES ('schema.version', '2');
				`)
				if err != nil {
					t.Fatalf("setup failed: %v", err)
				}
				return db
			},
			want:    2,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := tt.setup(t)
			defer db.Close()

			got, err := checkSchemaVersion(db)
			if (err != nil) != tt.wantErr {
				t.Fatalf("checkSchemaVersion() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Fatalf("checkSchemaVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_setSchemaVersion(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()

	_, err := db.Exec(`
		CREATE TABLE metadata (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("failed to create metadata: %v", err)
	}

	tx, err := db.Begin()
	if err != nil {
		t.Fatalf("failed to begin tx: %v", err)
	}

	if err := setSchemaVersion(tx, 1); err != nil {
		t.Fatalf("setSchemaVersion failed: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit failed: %v", err)
	}

	var v string
	err = db.QueryRow(
		`SELECT value FROM metadata WHERE key = 'schema.version'`,
	).Scan(&v)
	if err != nil {
		t.Fatalf("failed to read schema version: %v", err)
	}

	if v != "1" {
		t.Fatalf("schema.version = %s, want 1", v)
	}
}
