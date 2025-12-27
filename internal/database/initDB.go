package database

import (
	"database/sql"
	"genesys/internal/util"
	"path/filepath"

	_ "modernc.org/sqlite"
)



	
// Attempts to initilise an Sqlite Database with a specified schema on a specified path. Returns (int, error)
//
// Returns:
//   - 0, nil: Successfully initilised
//   - 1, err: Error during attempt
//   - 2, nil: Pre-existing Database with schema found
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

	if util.IsStateDBInitialised(db) {
		return 2,nil //BEST CASE, folder is ready, db is ready
	}

	schema:= `
		CREATE TABLE IF NOT EXISTS files (
			uuid TEXT PRIMARY KEY,
			name TEXT,
			relative_path TEXT,
			last_modified INTEGER,
			hash TEXT
		);
		CREATE TABLE IF NOT EXISTS remotes (
			name TEXT,
			link TEXT
		);
		CREATE TABLE IF NOT EXISTS metadata (
			key TEXT,
			value TEXT
		);
	`

	_, err = db.Exec(schema)
	if err != nil {
		return 1,err
	}
	return 0,nil // db didnt exist, or wasnt initialised but, now is.
}
