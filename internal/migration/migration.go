package migration

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
)

// Attempts Database Migrations
//
// Returns:
//   - 0: DB did not have schema before, and is now fully migrated
//   - 1: Error
//   - 2: DB was already at latest migration
//   - 3: DB was migrated to latest migration
func AttemptMigrations(db *sql.DB) (int, error) {

	//makes sure metadata table is always present for the checkSchemaVersion
	if _, err:= db.Exec(`			
				CREATE TABLE IF NOT EXISTS metadata (
				key TEXT PRIMARY KEY,
				value TEXT NOT NULL
			);`) ; err != nil {
		return 1, err
	}

	currentSchemaVersion, err := checkSchemaVersion(db)
	if err != nil {
		return 1, err //db error from helper, pass on
	}
	if currentSchemaVersion == migrations[len(migrations)-1].Version {
		return 2, nil //db already in latest state, no need to attempt migrations
	}
	initVersion := currentSchemaVersion

	for _, m := range migrations {
		if m.Version <= currentSchemaVersion {
			continue //older migration
		}
		tx, err := db.Begin()
		if err != nil {
			return 1, err //transaction error, problem with db
		}
		if err := m.Up(tx); err != nil {
			tx.Rollback()
			return 1, fmt.Errorf("DB Migration %d failed with error: %w", m.Version, err) //tx failed
		}
		if err := setSchemaVersion(tx, m.Version); err != nil {
			tx.Rollback()
			return 1, fmt.Errorf("Schema version update failed: %w", err) //schema version update failed, consistency conpromised
		}
		if err := tx.Commit(); err != nil {
			return 1, err //commit failed
		}
	}

	if initVersion == 0 {
		return 0, nil //db state was initialised sucessfully
	} else {
		return 3, nil //migration occured successfully
	}
}

//Checks existing schema version from metadata table, migration guarantees the presence of the table, always uphold the condition
func checkSchemaVersion(db *sql.DB) (int, error) {
	var vStr string
	err := db.QueryRow(`SELECT value from metadata WHERE key = 'schema.version'`).Scan(&vStr)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil //no schema version, i.e tampered with or fresh table, default to 0
		}
		return 0, err //general errors, no tables and other sql errors
	}

	v, err := strconv.Atoi(vStr)
	if err != nil {
		return 0, err //cant convert to int, data mismanaged
	}

	return v, nil //all is well, version returned
}

//Sets schema version in metadata table, migration guarentees metadata table existance, uphold that
func setSchemaVersion(tx *sql.Tx, ver int) error {
	_, err := tx.Exec(`INSERT INTO metadata(key, value) 
						VALUES ('schema.version', ?)
						ON CONFLICT(key) DO UPDATE SET value = excluded.value`, ver)
	return err//successful set or error
}
