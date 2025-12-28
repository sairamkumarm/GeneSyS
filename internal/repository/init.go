package repository

import (
	// "errors"
	// "fmt"
	"errors"
	"genesys/internal/database"
	"genesys/internal/util"
	"os"
	"path/filepath"
)

// Attempts to initialised a genesys repo, returns 4 possible status codes
//  - 0 : successfully initialised repo
//  - 1 : error during initialisaton of repo
//  - 2 : already initialised repo
//  - 3 : migration performed
func InitOrLoadRepo(path string) (int, error) {
	if path == "" {
		path = "."
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return 1, err
	}
	shouldCreate, err := util.ShouldCreateGeneSySFolder(absPath)
	folderPath := filepath.Join(absPath, ".genesys")
	if shouldCreate {
		err = os.MkdirAll(folderPath, 0755)
		if err != nil {
			return 1, err //could not create
		}
	} else {
		if err!=nil && !errors.Is(err,os.ErrNotExist) {
			return 1, err //should not create because of errors
		}
		//should not create cause it exists
	}
	status, err := database.AttemptInitSQLite(folderPath) //will try to create and/or check db state
	return status, err
}
