package settings

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func homeFolder() (string, error) { return os.UserHomeDir() }

// configFolder is $XDG_CONFIG_HOME, which counts only as a whole path, or .config below home.
func configFolder(home string) string {
	if folder := os.Getenv("XDG_CONFIG_HOME"); filepath.IsAbs(folder) {
		return folder
	}
	return filepath.Join(home, ".config")
}

// currentFolder is where the project lies, as the person knows it when they came through a link.
func currentFolder() (string, error) { return os.Getwd() }

func read(path string) ([]byte, error) { return os.ReadFile(path) }

// isHere says whether folder is the current one, links followed. A folder that isn't there is not.
func isHere(folder string) (bool, error) {
	there, err := os.Stat(folder)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	here, err := os.Stat(".")
	if err != nil {
		return false, err
	}
	return os.SameFile(there, here), nil
}
