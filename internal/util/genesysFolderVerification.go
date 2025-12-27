package util

import (
	"errors"
	"fmt"
	"path/filepath"
)

//Looks at folder and decides if genesys folder needs to be created.
//Returns true when path doesnt exist or a .genesys folder doesnt exist.
//Returns false when path inaccessible, path points to file, or error in checking if its a valid directory
func ShouldCreateGeneSySFolder(path string) (bool, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false, errors.New(fmt.Sprint("error access path:", path)) //cannot access path
	}
	exists := PathExists(absPath)
	if !exists {
		return true, nil //pointing to non existant path
	}
	err = IsValidDir(absPath)
	if err != nil {
		return false, err //pointing to non directory
	}
	dirPath := filepath.Join(absPath, ".genesys")
	exists = PathExists(dirPath)
	if exists {
		err = IsValidDir(dirPath)
		if err != nil {
			return false, err //.genesys is not a directory
		}
		return false, nil //.genesys is a directory, BEST CASE
	}
	return true, nil //.genesys doesnt exist
}

// Checks if, path is a valid and is a genesys repository, i.e has a .genesys metadata folder
// returns (bool, error)
func IsInitialisedGeneSySRepo(path string) (bool, error) {
	shouldCreate, err := ShouldCreateGeneSySFolder(path)
	if err != nil {
		return false, err
	}
	if shouldCreate {
		return false, nil
	}

	dbReady, err := IsStateDBInitialisedFromDirPath(filepath.Join(path, ".genesys"))
	if err != nil {
		return false, err
	}
	return !shouldCreate && dbReady, nil
}
