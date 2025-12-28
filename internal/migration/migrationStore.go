package migration

import "database/sql"

type Migration struct {
	Version int
	Up      func(*sql.Tx) error
}

var migrations = []Migration{
	{
		Version: 1,
		Up: func(tx *sql.Tx) error {
			_, err:= tx.Exec(`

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
			
			CREATE TABLE IF NOT EXISTS metadata (
				key TEXT PRIMARY KEY,
				value TEXT NOT NULL
			);
			`)
			return err
		},
	},
	{
		Version: 2,
		Up: func(tx *sql.Tx) error {
			_, err:= tx.Exec(`
			ALTER TABLE files ADD deleted INTEGER NOT NULL DEFAULT 0;
			`)
			return err
		},
	},
}