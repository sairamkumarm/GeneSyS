package database

import (
	"database/sql"
	"genesys/internal/migration"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Attempts to initilise/load an Sqlite Database and migrate schema on a specified path. Returns (int, error)
//
// Returns:
//   - 0, nil: Successfully initilised
//   - 1, err: Error during attempt
//   - 2, nil: Already Updated Database
//   - 3, nil: Prexisting Schema migrated successfully
func AttemptInitSQLite(metaDataFolderPath string) (int,error) {
	dbPath := filepath.Join(metaDataFolderPath, "state.db")
	db, err := sql.Open("sqlite",dbPath)
	if err != nil {
		return 1,err
	}
	if err:= db.Ping(); err!=nil{
		return 1,err
	}
	defer db.Close()

	return migration.AttemptMigrations(db)
}
